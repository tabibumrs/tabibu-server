package handlers

import (
	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/apierr"
)

func (h *Handler) List(c *pine.Ctx) error {
	query := c.Query("query")
	patients, err := h.repo.ListPatients(c.Context(), query)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(patients)
}
