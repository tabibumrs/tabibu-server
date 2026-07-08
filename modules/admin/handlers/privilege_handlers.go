package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	pkgprivileges "github.com/Nexus-Labs-254/Tabibu-Server/pkg/privileges"
)

type grantPrivilegeRequest struct {
	Privilege  string   `json:"privilege"`
	Privileges []string `json:"privileges"`
	Policy     string   `json:"policy"`
}

// GrantPrivilege handles POST /roles/:id/privileges.
// Accepts a single privilege, a list of privileges, or a named policy.
func (h *Handler) GrantPrivilege(c *pine.Ctx) error {
	roleID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid role id"})
	}
	req := new(grantPrivilegeRequest)
	if err := c.BindJSON(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}

	var toGrant []string
	switch {
	case req.Policy != "":
		p, ok := pkgprivileges.GetPolicy(req.Policy)
		if !ok {
			return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "unknown policy: " + req.Policy})
		}
		toGrant = p.Privileges
	case len(req.Privileges) > 0:
		toGrant = req.Privileges
	case req.Privilege != "":
		toGrant = []string{req.Privilege}
	default:
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "one of 'privilege', 'privileges', or 'policy' is required"})
	}

	if err := h.repo.GrantPrivileges(c.Context(), roleID, toGrant); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}

type revokePrivilegesRequest struct {
	Privileges []string `json:"privileges"`
	Policy     string   `json:"policy"`
}

// RevokePrivilege handles DELETE /roles/:id/privileges/:privilege — single revoke.
func (h *Handler) RevokePrivilege(c *pine.Ctx) error {
	roleID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid role id"})
	}
	privilege := c.Params("privilege")
	if privilege == "" {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "privilege is required"})
	}
	if err := h.repo.RevokePrivileges(c.Context(), roleID, []string{privilege}); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}

// RevokePrivileges handles POST /roles/:id/privileges/revoke — batch revoke by list or policy.
func (h *Handler) RevokePrivileges(c *pine.Ctx) error {
	roleID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid role id"})
	}
	req := new(revokePrivilegesRequest)
	if err := c.BindJSON(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid request body"})
	}

	var toRevoke []string
	switch {
	case req.Policy != "":
		p, ok := pkgprivileges.GetPolicy(req.Policy)
		if !ok {
			return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "unknown policy: " + req.Policy})
		}
		toRevoke = p.Privileges
	case len(req.Privileges) > 0:
		toRevoke = req.Privileges
	default:
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "'privileges' array or 'policy' name is required"})
	}

	if err := h.repo.RevokePrivileges(c.Context(), roleID, toRevoke); err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) ListRolePrivileges(c *pine.Ctx) error {
	roleID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(map[string]string{"error": "invalid role id"})
	}
	privs, err := h.repo.GetRolePrivileges(c.Context(), roleID)
	if err != nil {
		logger.Error(err.Error())
		return c.Status(http.StatusInternalServerError).JSON(map[string]string{"error": err.Error()})
	}
	return c.JSON(privs)
}

type privilegeCatalogResponse struct {
	Privileges []pkgprivileges.Info   `json:"privileges"`
	Policies   []pkgprivileges.Policy `json:"policies"`
}

// ListAllPrivileges handles GET /privileges — returns all declared privileges and built-in policies.
func (h *Handler) ListAllPrivileges(c *pine.Ctx) error {
	return c.JSON(privilegeCatalogResponse{
		Privileges: pkgprivileges.All(),
		Policies:   pkgprivileges.AllPolicies(),
	})
}
