package handlers

import (
	"net/http"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/apierr"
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
		return h.Error(c, apierr.CodeInvalidRoleID)
	}
	req := new(grantPrivilegeRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	var toGrant []string
	switch {
	case req.Policy != "":
		p, ok := pkgprivileges.GetPolicy(req.Policy)
		if !ok {
			// Message echoes the caller's invalid input — escape hatch.
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), "unknown policy: "+req.Policy)
		}
		toGrant = p.Privileges
	case len(req.Privileges) > 0:
		toGrant = req.Privileges
	case req.Privilege != "":
		toGrant = []string{req.Privilege}
	default:
		return h.Error(c, apierr.CodePrivilegeOrPolicyRequired)
	}

	if err := h.repo.GrantPrivileges(c.Context(), roleID, toGrant); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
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
		return h.Error(c, apierr.CodeInvalidRoleID)
	}
	privilege := c.Params("privilege")
	if privilege == "" {
		return h.Error(c, apierr.CodePrivilegeRequired)
	}
	if err := h.repo.RevokePrivileges(c.Context(), roleID, []string{privilege}); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

// RevokePrivileges handles POST /roles/:id/privileges/revoke — batch revoke by list or policy.
func (h *Handler) RevokePrivileges(c *pine.Ctx) error {
	roleID, err := c.ParamsInt("id")
	if err != nil {
		return h.Error(c, apierr.CodeInvalidRoleID)
	}
	req := new(revokePrivilegesRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	var toRevoke []string
	switch {
	case req.Policy != "":
		p, ok := pkgprivileges.GetPolicy(req.Policy)
		if !ok {
			// Message echoes the caller's invalid input — escape hatch.
			return apierr.Respond(c, http.StatusBadRequest, string(apierr.CodeInvalidRequest), "unknown policy: "+req.Policy)
		}
		toRevoke = p.Privileges
	case len(req.Privileges) > 0:
		toRevoke = req.Privileges
	default:
		return h.Error(c, apierr.CodePrivilegesOrPolicyRequired)
	}

	if err := h.repo.RevokePrivileges(c.Context(), roleID, toRevoke); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) ListRolePrivileges(c *pine.Ctx) error {
	roleID, err := c.ParamsInt("id")
	if err != nil {
		return h.Error(c, apierr.CodeInvalidRoleID)
	}
	privs, err := h.repo.GetRolePrivileges(c.Context(), roleID)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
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
