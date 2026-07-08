package handlers

import (
	"net/http"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
)

type loginRequest struct {
	Username string `json:"username" pine:"required"`
	Password string `json:"password" pine:"required"`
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

	user, person, err := h.repo.Authenticate(c.Context(), req.Username, req.Password)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(map[string]string{"error": "invalid credentials"})
	}

	isSuperAdmin := h.superAdminEmail != "" && strings.EqualFold(*person.Email, h.superAdminEmail)

	claims := auth.Claims{
		UserID:       user.ID,
		RoleID:       user.RoleID,
		DepartmentID: user.DepartmentID,
		Email:        *person.Email,
		IsSuperAdmin: isSuperAdmin,
	}
	token, err := auth.GenerateToken(claims, h.jwtSecret, h.tokenTTL)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}

	// Privileges are returned alongside the token so a client can build its own
	// permission rules (e.g. CASL) without a second round trip. super_admin gets
	// an empty list — bypass is signalled by is_super_admin, not enumerated.
	privileges := []string{}
	if !isSuperAdmin {
		fetched, err := h.repo.GetRolePrivileges(c.Context(), user.RoleID)
		if err != nil {
			logger.Error(err.Error())
			return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
		}
		if fetched != nil {
			privileges = fetched
		}
	}
	user.PasswordHash = "" // don't return the hash to the client
	// token is included in the response body so cross-origin clients (e.g.
	// app.tabibu.org calling nairobihospital.com) can store and send it via
	// Authorization: Bearer instead of relying on the HttpOnly cookie, which
	// browsers block for cross-origin requests. Same-origin clients may use
	// either the cookie or the token field — the auth middleware accepts both.
	return c.JSON(map[string]any{
		"token":          token,
		"user":           user,
		"person":         person,
		"is_super_admin": isSuperAdmin,
		"privileges":     privileges,
	})
}

// Logout clears the auth cookie. Idempotent and ungated — clearing a cookie
// that may not exist (or belongs to an already-invalid token) is harmless;
// mobile clients that never received the cookie just discard their local
// token instead and never need to call this.
func (h *Handler) Logout(c *pine.Ctx) error {
	c.DeleteCookie(auth.CookieName)
	return c.SendStatus(http.StatusNoContent)
}
