package handlers

import (
	"errors"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/patients/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

// VoidPatient handles DELETE /patients/:id.
func (h *Handler) VoidPatient(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return h.Error(c, apierr.CodeUnauthenticated)
	}
	reason := c.Query("reason")

	if err := h.repo.VoidPatient(c.Context(), id, claims.UserID, reason); err != nil {
		if errors.Is(err, repo.ErrPatientNotFound) {
			return h.Error(c, apierr.CodePatientNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}
