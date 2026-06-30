package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
)

type grantPrivilegeRequest struct {
	Privilege string `json:"privilege"`
}

func (h *Handler) GrantPrivilege(c *pine.Ctx) error {
	roleID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid role id"})
	}

	req := new(grantPrivilegeRequest)
	if err := c.BindJSON(req); err != nil || req.Privilege == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "privilege is required"})
	}

	if err := h.repo.GrantPrivilege(c.Context(), roleID, req.Privilege); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) RevokePrivilege(c *pine.Ctx) error {
	roleID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid role id"})
	}
	privilege := c.Params("privilege")
	if privilege == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "privilege is required"})
	}

	if err := h.repo.RevokePrivilege(c.Context(), roleID, privilege); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}
