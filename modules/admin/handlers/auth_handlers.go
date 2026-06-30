package handlers

import (
	"net/http"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login is the only unauthenticated admin route — it's how a caller gets a
// token in the first place.
func (h *Handler) Login(c *pine.Ctx) error {
	req := new(loginRequest)
	if err := c.BindJSON(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}
	if req.Username == "" || req.Password == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "username and password are required"})
	}

	user, email, err := h.repo.Authenticate(c.Context(), req.Username, req.Password)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "invalid credentials"})
	}

	claims := auth.Claims{
		UserID:       user.ID,
		RoleID:       user.RoleID,
		Email:        email,
		IsSuperAdmin: h.superAdminEmail != "" && strings.EqualFold(email, h.superAdminEmail),
	}
	token, err := auth.GenerateToken(claims, h.jwtSecret, h.tokenTTL)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}

	return c.JSON(map[string]string{"token": token})
}
