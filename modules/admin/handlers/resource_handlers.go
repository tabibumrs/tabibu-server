package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
)

// These four handlers are generic — :table and :id work for patients or any
// other table, today or in the future, with no new code per table.

func (h *Handler) RestrictResource(c *pine.Ctx) error {
	table, id := c.Params("table"), c.Params("id")
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "unauthenticated"})
	}

	if err := h.repo.RestrictResource(c.Context(), table, id, claims.UserID); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) UnrestrictResource(c *pine.Ctx) error {
	table, id := c.Params("table"), c.Params("id")

	if err := h.repo.UnrestrictResource(c.Context(), table, id); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}

type grantResourceAccessRequest struct {
	UserID string `json:"user_id" pine:"required"`
}

func (h *Handler) GrantResourceAccess(c *pine.Ctx) error {
	table, id := c.Params("table"), c.Params("id")
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "unauthenticated"})
	}

	req := new(grantResourceAccessRequest)
	if err := c.BindJSON(req); err != nil || req.UserID == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "user_id is required"})
	}

	if err := h.repo.GrantResourceAccess(c.Context(), table, id, req.UserID, claims.UserID); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) RevokeResourceAccess(c *pine.Ctx) error {
	table, id, userID := c.Params("table"), c.Params("id"), c.Params("userId")

	if err := h.repo.RevokeResourceAccess(c.Context(), table, id, userID); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}
