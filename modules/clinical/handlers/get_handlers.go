package handlers

import (
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) GetVitals(c *pine.Ctx) error {
	encounterID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	result, err := h.repo.GetVitals(c.Context(), encounterID)
	if err != nil {
		return h.Error(c, apierr.CodeEncounterNotFound)
	}
	return c.JSON(result)
}

// ListVitals serves "all vitals" (no filters) and "one patient's vitals"
// (?patient_id=) — a flat, patient_id-filterable list, unlike GetVitals'
// single-encounter lookup above.
func (h *Handler) ListVitals(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"obs_datetime"}, "obs_datetime", listquery.OrderDesc)
	if err != nil {
		return err
	}
	filters := models.ListVitalsFilters{
		PatientID: c.Query("patient_id"),
	}
	page, err := h.repo.ListVitals(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}
