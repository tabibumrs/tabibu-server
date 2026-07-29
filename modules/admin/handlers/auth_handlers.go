package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/admin/privileges"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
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
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.Username == "" || req.Password == "" {
		return h.Error(c, apierr.CodeUsernameAndPasswordRequired)
	}

	user, person, err := h.repo.Authenticate(c.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, repo.ErrAccountLocked) {
			return h.Error(c, apierr.CodeAccountLocked)
		}
		return h.Error(c, apierr.CodeInvalidCredentials)
	}

	isSuperAdmin := h.superAdminEmail != "" && strings.EqualFold(*person.Email, h.superAdminEmail)

	claims := auth.Claims{
		UserID:       user.ID,
		PersonID:     user.PersonID,
		RoleID:       user.RoleID,
		DepartmentID: user.DepartmentID,
		Email:        *person.Email,
		IsSuperAdmin: isSuperAdmin,
	}
	token, err := auth.GenerateToken(claims, h.jwtSecret, h.tokenTTL)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}

	// Privileges are returned alongside the token so a client can build its own
	// permission rules (e.g. CASL) without a second round trip. super_admin gets
	// an empty list — bypass is signalled by is_super_admin, not enumerated.
	privileges := []string{}
	if !isSuperAdmin {
		fetched, err := h.repo.ListRolePrivileges(c.Context(), user.RoleID)
		if err != nil {
			return h.Error(c, apierr.CodeInternal, err)
		}
		if fetched != nil {
			privileges = fetched
		}
	}
	user.Redact() // never return the password hash or lockout state to the client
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

// Account returns fresh user + person + privileges for the given :id.
// Self-fetch is always allowed; fetching another user's account requires ViewUsers.
func (h *Handler) Account(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, _ := middlewares.CurrentUser(c)

	if claims.UserID != id {
		hasPrivilege, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ViewUsers)
		if err != nil {
			return h.Error(c, apierr.CodeInternal, err)
		}
		if !claims.IsSuperAdmin && !hasPrivilege {
			return h.Error(c, apierr.CodeForbidden)
		}
	}

	user, person, err := h.repo.GetAccount(c.Context(), id)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	isSuperAdmin := h.superAdminEmail != "" && strings.EqualFold(*person.Email, h.superAdminEmail)
	rolePrivileges := []string{}
	if !isSuperAdmin {
		fetched, err := h.repo.ListRolePrivileges(c.Context(), user.RoleID)
		if err != nil {
			return h.Error(c, apierr.CodeInternal, err)
		}
		if fetched != nil {
			rolePrivileges = fetched
		}
	}
	user.Redact()
	return c.JSON(map[string]any{
		"user":           user,
		"person":         person,
		"is_super_admin": isSuperAdmin,
		"privileges":     rolePrivileges,
	})
}

type resetPasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password" pine:"required"`
}

func (h *Handler) ResetPassword(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	claims, _ := middlewares.CurrentUser(c)

	isAdmin, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageUsers)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}

	bypass := claims.IsSuperAdmin || isAdmin

	// Non-admin users may only reset their own password.
	if !bypass && claims.UserID != id {
		return h.Error(c, apierr.CodeCannotResetOthersPassword)
	}

	req := new(resetPasswordRequest)
	if err := c.BindJSON(req); err != nil || req.NewPassword == "" {
		return h.Error(c, apierr.CodeNewPasswordRequired)
	}
	if !bypass && req.CurrentPassword == "" {
		return h.Error(c, apierr.CodeCurrentPasswordRequired)
	}
	if err := auth.ValidatePasswordPolicy(req.NewPassword); err != nil {
		// Message is genuinely dynamic (one of two fixed strings from
		// pkg/auth, but not worth a dedicated Code split) — escape hatch.
		return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), err.Error())
	}

	if err := h.repo.ResetPassword(c.Context(), id, req.CurrentPassword, req.NewPassword, bypass); err != nil {
		if strings.Contains(err.Error(), "current password is incorrect") {
			return h.Error(c, apierr.CodeCurrentPasswordIncorrect)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(map[string]string{"status": "ok"})
}

// Logout clears the auth cookie. Idempotent and ungated — clearing a cookie
// that may not exist (or belongs to an already-invalid token) is harmless;
// mobile clients that never received the cookie just discard their local
// token instead and never need to call this.
func (h *Handler) Logout(c *pine.Ctx) error {
	c.DeleteCookie(auth.CookieName)
	return c.SendStatus(http.StatusNoContent)
}
