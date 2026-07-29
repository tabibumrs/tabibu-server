package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createRoleRequest struct {
	Name        string `json:"name"        pine:"required"`
	Group       string `json:"group"       pine:"required"`
	Description string `json:"description"`
}

type updateRoleRequest struct {
	Name        *string `json:"name"`
	RoleGroup   *string `json:"group"`
	Description *string `json:"description"`
}

func (h *Handler) CreateRole(c *pine.Ctx) error {
	req := new(createRoleRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.Name == "" || req.Group == "" {
		return h.Error(c, apierr.CodeNameAndGroupRequired)
	}
	role, err := h.repo.CreateRole(c.Context(), req.Name, req.Group, req.Description)
	if err != nil {
		if errors.Is(err, repo.ErrRoleNameTaken) {
			return h.Error(c, apierr.CodeRoleNameTaken)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}

	if err := h.messaging.PublishRoleCreated(c.Context(), role); err != nil {
		logger.Error(err.Error())
	}

	return c.Status(http.StatusCreated).JSON(role)
}

func (h *Handler) ListRoles(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"name"}, "name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListRoles(c.Context(), p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetRole(c *pine.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return h.Error(c, apierr.CodeValidRoleIDRequired)
	}
	role, err := h.repo.GetRole(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeRoleNotFound)
	}
	return c.JSON(listquery.NewData(role))
}

func (h *Handler) UpdateRole(c *pine.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return h.Error(c, apierr.CodeValidRoleIDRequired)
	}
	req := new(updateRoleRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	role, err := h.repo.UpdateRole(c.Context(), id, repo.UpdateRoleRequest{
		Name:        req.Name,
		RoleGroup:   req.RoleGroup,
		Description: req.Description,
	})
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrRoleNotFound):
			return h.Error(c, apierr.CodeRoleNotFound)
		case errors.Is(err, repo.ErrRoleNameTaken):
			return h.Error(c, apierr.CodeRoleNameTaken)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}

	if err := h.messaging.PublishRoleUpdated(c.Context(), role); err != nil {
		logger.Error(err.Error())
	}

	return c.JSON(role)
}

// RetireRole follows the same Void<Entity> shape as
// modules/patients/handlers/delete_handlers.go's VoidPatient: reason comes
// from a query param (never a JSON body), retired_by is the acting admin.
func (h *Handler) RetireRole(c *pine.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return h.Error(c, apierr.CodeValidRoleIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.RetireRole(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrRoleNotFound) {
			return h.Error(c, apierr.CodeRoleNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}

	if err := h.messaging.PublishRoleRetired(c.Context(), id); err != nil {
		logger.Error(err.Error())
	}

	return c.SendStatus(http.StatusNoContent)
}
