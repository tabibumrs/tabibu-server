package handlers

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) GetPatient(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}

	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}

	can, err := h.rbac.CanAccessResource(c.Context(), claims.UserID, claims.RoleID, claims.IsSuperAdmin, "patients", id)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if !can {
		return h.Error(c, apierr.CodeForbidden)
	}

	patient, err := h.repo.GetPatient(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodePatientNotFound)
	}
	return c.JSON(listquery.NewData(patient))
}
