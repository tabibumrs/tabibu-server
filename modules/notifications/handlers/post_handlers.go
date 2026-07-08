package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/apierr"
)

// RegisterDevice registers or updates a push token for a person's device.
// Called by the mobile client on login or when the OS issues a new token.
func (h *Handler) RegisterDevice(c *pine.Ctx) error {
	req := new(models.PushNotificationData)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.PersonID == "" || req.PushToken == "" {
		return h.Error(c, apierr.CodePersonIDAndPushTokenRequired)
	}

	if err := h.repo.UpsertPushToken(c.Context(), *req); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}

	return c.Status(http.StatusOK).JSON(map[string]string{"status": "ok"})
}
