package handlers

import (
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) GetVisit(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	visit, err := h.repo.GetVisit(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeVisitNotFound)
	}
	return c.JSON(visit)
}

func (h *Handler) ListVisitsForPatient(c *pine.Ctx) error {
	patientID := c.Query("patient_id")
	if patientID == "" {
		return h.Error(c, apierr.CodePatientIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"date_started"}, "date_started", listquery.OrderDesc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListVisitsForPatient(c.Context(), patientID, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetEncounter(c *pine.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	enc, err := h.repo.GetEncounter(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeEncounterNotFound)
	}
	return c.JSON(enc)
}
