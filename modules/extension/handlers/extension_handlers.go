package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/privileges"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
)

func (h *Handler) ListExtensions(c *pine.Ctx) error {
	category := c.Query("category")
	enabledOnly := c.Query("enabled") == "true"

	exts, err := h.repo.ListExtensions(c.Context(), category, enabledOnly)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(exts)
}

func (h *Handler) GetExtension(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "name is required"})
	}
	ext, err := h.repo.GetExtension(c.Context(), name)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "extension not found"})
	}
	return c.JSON(ext)
}

type installExtensionRequest struct {
	// Source is a local .tabibu package path or a registry extension name.
	Source string `json:"source"`
}

func (h *Handler) InstallExtension(c *pine.Ctx) error {
	req := new(installExtensionRequest)
	if err := c.BindJSON(req); err != nil || req.Source == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "source is required"})
	}
	if err := h.runtime.Install(c.Context(), req.Source); err != nil {
		logger.Error("extension: install: " + err.Error())
		return c.Status(http.StatusUnprocessableEntity).JSON(map[string]string{"error": err.Error()})
	}
	// For bare registry names the DB row is available immediately after Install.
	if isRegistryName(req.Source) {
		if ext, err := h.repo.GetExtension(c.Context(), req.Source); err == nil {
			_ = h.runtime.Start(c.Context(), ext.Name)
			return c.Status(http.StatusCreated).JSON(ext)
		}
	}
	return c.Status(http.StatusCreated).JSON(map[string]string{"status": "installed"})
}

// isRegistryName returns true when source is a bare registry name (no slashes or dots),
// allowing us to look up the installed DB row immediately after Install returns.
func isRegistryName(source string) bool {
	for _, ch := range source {
		if ch == '/' || ch == '\\' || ch == '.' {
			return false
		}
	}
	return source != ""
}

func (h *Handler) UpdateConfig(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "name is required"})
	}
	var raw json.RawMessage
	if err := c.BindJSON(&raw); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}

	if err := h.repo.UpdateExtensionConfig(c.Context(), name, raw); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}

	// Push the updated config to the running extension via stdin.
	if err := h.runtime.PushConfigUpdate(c.Context(), name, raw); err != nil {
		logger.Error("extension: config push: " + err.Error())
	}
	return c.JSON(map[string]string{"status": "ok"})
}

type setEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

func (h *Handler) SetEnabled(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "name is required"})
	}

	req := new(setEnabledRequest)
	if err := c.BindJSON(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}

	if err := h.repo.SetExtensionEnabled(c.Context(), name, req.Enabled); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}

	if req.Enabled {
		_ = h.runtime.Start(c.Context(), name)
	} else {
		_ = h.runtime.Stop(c.Context(), name)
	}
	return c.JSON(map[string]string{"status": "ok"})
}

func (h *Handler) ReloadExtension(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "name is required"})
	}

	claims, _ := middlewares.CurrentUser(c)
	ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageExtensions)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	if !ok && !claims.IsSuperAdmin {
		return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "forbidden"})
	}

	_ = h.runtime.Stop(c.Context(), name)
	if err := h.runtime.Start(c.Context(), name); err != nil {
		logger.Error("extension: reload: start: " + err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(map[string]string{"status": "reload_requested"})
}

func (h *Handler) UpdateExtension(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "name is required"})
	}

	claims, _ := middlewares.CurrentUser(c)
	ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageExtensions)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	if !ok && !claims.IsSuperAdmin {
		return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "forbidden"})
	}

	_ = h.runtime.Stop(c.Context(), name)
	if err := h.runtime.Install(c.Context(), name); err != nil {
		logger.Error("extension: update: install: " + err.Error())
		return c.Status(http.StatusBadGateway).JSON(map[string]string{"error": "update failed: " + err.Error()})
	}
	if err := h.runtime.Start(c.Context(), name); err != nil {
		logger.Error("extension: update: start: " + err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(map[string]string{"status": "update_requested"})
}

func (h *Handler) RemoveExtension(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "name is required"})
	}

	claims, _ := middlewares.CurrentUser(c)
	ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageExtensions)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	if !ok && !claims.IsSuperAdmin {
		return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "forbidden"})
	}

	_ = h.runtime.Stop(c.Context(), name)

	if err := h.repo.DeleteExtension(c.Context(), name); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(map[string]string{"status": "ok"})
}

// ExtToken issues a short-lived JWT for the named extension.
// POST /v1/extensions/:name/token — auth: extension API key (startup token exchange)
// GET  /v1/extensions/:name/token — auth: user JWT (app fetches for WebView)
func (h *Handler) ExtToken(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "name is required"})
	}

	ext, err := h.repo.GetExtension(c.Context(), name)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "extension not found"})
	}

	// POST is the extension's API-key startup exchange. Verify the key belongs to
	// this specific extension to prevent cross-extension token impersonation.
	if c.Request.Method == http.MethodPost {
		if claims, ok := middlewares.CurrentUser(c); ok && claims.IsExtension() {
			if claims.Subject != name {
				return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "forbidden"})
			}
		}
	}

	// GET /token is the user-JWT path (app fetching token for a WebView). The caller
	// must hold ALL of the extension's required privileges. Super admins and extension
	// callers (POST path) bypass this check.
	if len(ext.RequiredPrivileges) > 0 {
		if claims, ok := middlewares.CurrentUser(c); ok && !claims.IsSuperAdmin && !claims.IsExtension() {
			for _, priv := range ext.RequiredPrivileges {
				hasPriv, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, priv)
				if err != nil {
					logger.Error(err.Error())
					return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": "could not check privileges"})
				}
				if !hasPriv {
					return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "forbidden"})
				}
			}
		}
	}

	privs := ext.RequiredPrivileges

	// GET (user WebView): sign with the ephemeral ext secret so only the extension
	// runtime can validate these tokens — the main auth secret stays isolated.
	// POST (extension API-key exchange): sign with the main auth secret so Tabibu's
	// standard auth middleware can validate the token on subsequent extension calls.
	secret := h.jwtSecret
	if c.Request.Method == http.MethodGet {
		secret = h.extViewSecret
	}

	const ttl = time.Hour
	signed, err := auth.GenerateExtensionToken(ext.Name, privs, secret, ttl)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": "could not issue token"})
	}
	return c.JSON(map[string]any{
		"token":      signed,
		"expires_in": int(ttl.Seconds()),
		"token_type": "Bearer",
	})
}
