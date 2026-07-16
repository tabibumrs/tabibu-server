package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	"github.com/tabibumrs/tabibu-server/modules/clinical/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

// RecordVitals handles POST /encounters/:id/vitals. The request is a
// generic list of concept/value pairs — see models.ObservationEntry — not a
// fixed per-vital struct, so a new vital a hospital needs later is a data
// change (add to the Vital Signs concept set), never a code change.
func (h *Handler) RecordVitals(c *pine.Ctx) error {
	encounterID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(models.RecordVitalsRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if len(req.Observations) == 0 {
		return h.Error(c, apierr.CodeNoVitalsProvided)
	}

	claims, _ := middlewares.CurrentUser(c)
	result, err := h.repo.RecordVitals(c.Context(), claims, encounterID, *req)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrEncounterNotFound):
			return h.Error(c, apierr.CodeEncounterNotFound)
		case errors.Is(err, repo.ErrConceptNotFound):
			return h.Error(c, apierr.CodeConceptNotFound)
		case errors.Is(err, repo.ErrConceptNotInSet):
			return h.Error(c, apierr.CodeConceptNotInSet)
		default:
			return h.Error(c, apierr.CodeInternal, err)
		}
	}
	return c.Status(http.StatusCreated).JSON(result)
}
