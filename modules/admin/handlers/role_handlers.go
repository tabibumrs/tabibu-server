package handlers

import (
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createRoleRequest struct {
	Name        string `json:"name"        pine:"required"`
	Group       string `json:"group"       pine:"required"`
	Description string `json:"description"`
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
		return h.Error(c, apierr.CodeInternal, err)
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
	return c.JSON(role)
}
