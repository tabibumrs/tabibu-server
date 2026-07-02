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

	isSuperAdmin := h.superAdminEmail != "" && strings.EqualFold(email, h.superAdminEmail)

	claims := auth.Claims{
		UserID:       user.ID,
		RoleID:       user.RoleID,
		Email:        email,
		IsSuperAdmin: isSuperAdmin,
	}
	token, err := auth.GenerateToken(claims, h.jwtSecret, h.tokenTTL)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}

	// Privileges are returned alongside the token so a client can build its own
	// permission rules (e.g. CASL) without a second round trip. super_admin gets
	// an empty list — bypass is signalled by is_super_admin, not enumerated.
	privileges := []string{}
	if !isSuperAdmin {
		fetched, err := h.repo.GetRolePrivileges(c.Context(), user.RoleID)
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
		}
		if fetched != nil {
			privileges = fetched
		}
	}

	// The token is never returned in the response body — only as this
	// HttpOnly cookie. Returning it in JSON as well would defeat the point of
	// HttpOnly: a cookie's HttpOnly flag only stops JS from reading it via
	// document.cookie *after* it's stored, it does nothing to protect a copy
	// sitting in the body of the very response that set it. Any XSS able to
	// read a fetch/axios response would get the token regardless of the
	// cookie's flags.
	//
	// Web clients never need the raw value at all — the browser attaches the
	// cookie automatically (Authenticate falls back to it when there's no
	// Authorization header), and JS can't read Set-Cookie either way (it's a
	// forbidden response header by spec). Mobile clients have no equivalent
	// cookie jar, so they extract the token from this same Set-Cookie header
	// instead (RN's networking layer, unlike a browser, exposes it) and send
	// it explicitly as a Bearer header on subsequent requests.
	//
	// NOTE: a credentialed cross-origin cookie requires AllowedOrigins to be
	// the frontend's exact origin, not "*" — the CORS spec forbids combining
	// a wildcard origin with Access-Control-Allow-Credentials. Set ALLOWED_URL
	// accordingly wherever the web frontend doesn't share the backend's origin.
	c.SetCookie(pine.Cookie{
		Name:     auth.CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(h.tokenTTL.Seconds()),
		Secure:   true,
		HttpOnly: true,
		SameSite: pine.SameSiteNone,
	})

	return c.JSON(map[string]any{
		"role_id":        user.RoleID,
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
