package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
)

func (h *Handler) List(c *pine.Ctx) error {
	query := c.Query("query")
	patients, err := h.repo.ListPatients(c.Context(), query)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(patients)
}
