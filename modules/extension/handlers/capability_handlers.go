package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
)

// GetCapabilities returns the RBAC-filtered capability set for the current user.
// Super admins and API-key callers receive all capabilities (nil privilege filter).
// Regular users receive only capabilities whose extension requires a privilege
// the user's role holds.
//
// GET /v1/capabilities
func (h *Handler) GetCapabilities(c *pine.Ctx) error {
	claims, _ := middlewares.CurrentUser(c)

	var privs []string
	if !claims.IsSuperAdmin {
		var err error
		privs, err = h.rbac.ListPrivileges(c.Context(), claims.RoleID)
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(
				map[string]string{"error": "failed to load privileges"},
			)
		}
	}

	caps := h.runtime.GetCapabilities(c.Context(), privs)
	return c.JSON(caps)
}

// InvokeAction routes an action invocation to the owning extension and returns
// its result. The request body is forwarded as-is to the extension; the
// response is the extension's raw JSON result.
//
// POST /v1/actions/:id
func (h *Handler) InvokeAction(c *pine.Ctx) error {
	actionID := c.Params("id")

	// Enforce the same privilege gate as GetCapabilities: non-admin callers must
	// hold all privileges required by the extension that owns the action.
	claims, _ := middlewares.CurrentUser(c)
	if !claims.IsSuperAdmin {
		privReqs, found := h.runtime.ActionPrivileges(c.Context(), actionID)
		if !found {
			return c.Status(http.StatusNotFound).JSON(map[string]string{"error": "action not found"})
		}
		if len(privReqs) > 0 {
			userPrivs, err := h.rbac.ListPrivileges(c.Context(), claims.RoleID)
			if err != nil {
				return c.Status(http.StatusInternalServerError).JSON(
					map[string]string{"error": "failed to load privileges"},
				)
			}
			privSet := make(map[string]bool, len(userPrivs))
			for _, p := range userPrivs {
				privSet[p] = true
			}
			for _, req := range privReqs {
				if !privSet[req] {
					return c.Status(http.StatusForbidden).JSON(map[string]string{"error": "forbidden"})
				}
			}
		}
	}

	var input json.RawMessage
	if c.Request.Body != nil {
		if err := json.NewDecoder(c.Request.Body).Decode(&input); err != nil && err.Error() != "EOF" {
			return c.Status(http.StatusBadRequest).JSON(
				map[string]string{"error": "invalid JSON body"},
			)
		}
	}

	result, err := h.runtime.InvokeAction(c.Context(), actionID, input)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(
			map[string]string{"error": err.Error()},
		)
	}

	return c.JSON(result)
}
