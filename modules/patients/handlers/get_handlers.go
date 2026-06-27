package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
)

func (h *Handler) Get(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "id is required"})
	}

	patient, err := h.repo.GetPatient(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "patient not found"})
	}
	return c.JSON(patient)
}
