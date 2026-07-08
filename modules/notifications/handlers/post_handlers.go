package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/models"
)

// RegisterDevice registers or updates a push token for a person's device.
// Called by the mobile client on login or when the OS issues a new token.
func (h *Handler) RegisterDevice(c *pine.Ctx) error {
	req := new(models.PushNotificationData)
	if err := c.BindJSON(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}
	if req.PersonID == "" || req.PushToken == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "person_id and push_token are required"})
	}

	if err := h.repo.UpsertPushToken(c.Context(), *req); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(map[string]string{"status": "ok"})
}
