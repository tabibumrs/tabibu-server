package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
)

func (h *Handler) Get(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "id is required"})
	}

	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "unauthenticated"})
	}

	can, err := h.rbac.CanAccessResource(c.Context(), claims.UserID, claims.RoleID, claims.IsSuperAdmin, "patients", id)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	if !can {
		return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "forbidden"})
	}

	patient, err := h.repo.GetPatient(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "patient not found"})
	}
	return c.JSON(patient)
}
