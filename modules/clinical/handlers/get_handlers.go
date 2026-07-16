package handlers

import (
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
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
