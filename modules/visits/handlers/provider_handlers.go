package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/modules/visits/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// ListEncounterRoles handles GET /encounters/roles.
func (h *Handler) ListEncounterRoles(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"name"}, "name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListEncounterRolesFilters{
		Query:          c.Query("query"),
		IncludeRetired: c.Query("include_retired") == "true",
	}
	page, err := h.repo.ListEncounterRoles(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

type createEncounterRoleRequest struct {
	Name string `json:"name"`
}

// CreateEncounterRole handles POST /encounters/roles.
func (h *Handler) CreateEncounterRole(c *pine.Ctx) error {
	req := new(createEncounterRoleRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.Name == "" {
		return h.Error(c, apierr.CodeNameRequired)
	}
	role, err := h.repo.CreateEncounterRole(c.Context(), req.Name)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(role)
}

// AddEncounterProvider handles POST /encounters/:id/providers.
func (h *Handler) AddEncounterProvider(c *pine.Ctx) error {
	encounterID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.AddEncounterProviderRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.StaffID == "" || req.EncounterRoleID == 0 {
		return h.Error(c, apierr.CodeStaffIDAndRoleRequired)
	}

	entry, err := h.repo.AddEncounterProvider(c.Context(), encounterID, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrEncounterNotFound):
			return h.Error(c, apierr.CodeEncounterNotFound)
		case errors.Is(err, repo.ErrEncounterRoleNotFound):
			return h.Error(c, apierr.CodeEncounterRoleNotFound)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.Status(http.StatusCreated).JSON(entry)
}

// ListEncounterProviders handles GET /encounters/:id/providers.
func (h *Handler) ListEncounterProviders(c *pine.Ctx) error {
	encounterID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	entries, err := h.repo.ListEncounterProviders(c.Context(), encounterID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(entries)
}

// RemoveEncounterProvider handles DELETE /providers/:id.
func (h *Handler) RemoveEncounterProvider(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.RemoveEncounterProvider(c.Context(), id); err != nil {
		if errors.Is(err, repo.ErrEncounterProviderNotFound) {
			return h.Error(c, apierr.CodeEncounterProviderNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}
