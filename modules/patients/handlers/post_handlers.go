package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
)

func (h *Handler) Register(c *pine.Ctx) error {
	req := new(models.RegisterRequest)
	if err := c.BindJSON(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}
	if req.GivenName == "" || req.FamilyName == "" || req.Sex == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "given_name, family_name and sex are required"})
	}

	claims, _ := middlewares.CurrentUser(c)
	patient, err := h.repo.Register(c.Context(), claims, *req)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}

	if err := h.messaging.PublishPatientRegistered(c.Context(), patient); err != nil {
		logger.Error(err.Error())
	}

	return c.Status(http.StatusCreated).JSON(patient)
}
