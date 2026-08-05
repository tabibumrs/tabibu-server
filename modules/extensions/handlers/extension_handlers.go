package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	"github.com/tabibumrs/tabibu-server/modules/extensions/models"
	"github.com/tabibumrs/tabibu-server/modules/extensions/privileges"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

func (h *Handler) ListExtensions(c *pine.Ctx) error {
	p, err := listquery.ParseParams(c, []string{"name"}, "name", listquery.OrderAsc)
	if err != nil {
		return err
	}
	filters := models.ListFilters{Category: c.Query("category"), EnabledOnly: c.Query("enabled") == "true"}

	page, err := h.repo.ListExtensions(c.Context(), filters, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

func (h *Handler) GetExtension(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return h.Error(c, apierr.CodeNameRequired)
	}
	ext, err := h.repo.GetExtension(c.Context(), name)
	if err != nil {
		return h.Error(c, apierr.CodeExtensionNotFound)
	}
	return c.JSON(listquery.NewData(ext))
}

type installExtensionRequest struct {
	// Source is a local .tabibu package path or a registry extension name.
	Source string `json:"source"`
}

func (h *Handler) InstallExtension(c *pine.Ctx) error {
	req := new(installExtensionRequest)
	if err := c.BindJSON(req); err != nil || req.Source == "" {
		return h.Error(c, apierr.CodeSourceRequired)
	}
	if err := h.runtime.Install(c.Context(), req.Source); err != nil {
		logger.Error("extension: install: " + err.Error())
		// Forwards the raw install-failure text verbatim — escape hatch.
		return apierr.Respond(c, http.StatusUnprocessableEntity, string(apierr.CodeInvalidRequest), err.Error())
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
		return h.Error(c, apierr.CodeNameRequired)
	}
	var raw json.RawMessage
	if err := c.BindJSON(&raw); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	if err := h.repo.UpdateExtensionConfig(c.Context(), name, raw); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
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
		return h.Error(c, apierr.CodeNameRequired)
	}

	req := new(setEnabledRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	if err := h.repo.SetExtensionEnabled(c.Context(), name, req.Enabled); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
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
		return h.Error(c, apierr.CodeNameRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageExtensions)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if !ok && !claims.IsSuperAdmin {
		return h.Error(c, apierr.CodeForbidden)
	}

	_ = h.runtime.Stop(c.Context(), name)
	if err := h.runtime.Start(c.Context(), name); err != nil {
		logger.Error("extension: reload: start: " + err.Error())
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(map[string]string{"status": "reload_requested"})
}

func (h *Handler) UpdateExtension(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return h.Error(c, apierr.CodeNameRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageExtensions)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if !ok && !claims.IsSuperAdmin {
		return h.Error(c, apierr.CodeForbidden)
	}

	_ = h.runtime.Stop(c.Context(), name)
	if err := h.runtime.Install(c.Context(), name); err != nil {
		logger.Error("extension: update: install: " + err.Error())
		// Prefix + dynamic upstream error — escape hatch.
		return apierr.Respond(c, http.StatusBadGateway, string(apierr.CodeInternal), "update failed: "+err.Error())
	}
	if err := h.runtime.Start(c.Context(), name); err != nil {
		logger.Error("extension: update: start: " + err.Error())
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(map[string]string{"status": "update_requested"})
}

func (h *Handler) RemoveExtension(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return h.Error(c, apierr.CodeNameRequired)
	}

	claims, _ := middlewares.CurrentUser(c)
	ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, privileges.ManageExtensions)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	if !ok && !claims.IsSuperAdmin {
		return h.Error(c, apierr.CodeForbidden)
	}

	_ = h.runtime.Stop(c.Context(), name)

	if err := h.repo.DeleteExtension(c.Context(), name); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(map[string]string{"status": "ok"})
}

// ExtToken issues a short-lived JWT for the named extension.
// POST /v1/extensions/:name/token — auth: extension API key (startup token exchange)
// GET  /v1/extensions/:name/token — auth: user JWT (app fetches for WebView)
func (h *Handler) ExtToken(c *pine.Ctx) error {
	name := c.Params("name")
	if name == "" {
		return h.Error(c, apierr.CodeNameRequired)
	}

	ext, err := h.repo.GetExtension(c.Context(), name)
	if err != nil {
		return h.Error(c, apierr.CodeExtensionNotFound)
	}

	// POST is the extension's API-key startup exchange. Verify the key belongs to
	// this specific extension to prevent cross-extension token impersonation.
	if c.Request.Method == http.MethodPost {
		if claims, ok := middlewares.CurrentUser(c); ok && claims.IsExtension() {
			if claims.Subject != name {
				return h.Error(c, apierr.CodeForbidden)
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
					return h.Error(c, apierr.CodePrivilegeCheckFailed, err)
				}
				if !hasPriv {
					return h.Error(c, apierr.CodeForbidden)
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
		return h.Error(c, apierr.CodeTokenIssueFailed, err)
	}
	return c.JSON(map[string]any{
		"token":      signed,
		"expires_in": int(ttl.Seconds()),
		"token_type": "Bearer",
	})
}
