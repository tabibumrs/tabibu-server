package handlers

import (
	"slices"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	"github.com/tabibumrs/tabibu-server/modules/files/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo repo.Repository
	// rbac is nil on the API-key routes, where the key is the boundary.
	rbac module.RBACChecker
}

func New(r repo.Repository, rbac module.RBACChecker) *Handler {
	return &Handler{repo: r, rbac: rbac}
}

type access int

const (
	read access = iota
	write
)

// authorize checks the caller holds the owning resource's read or write
// privilege — the per-resource equivalent of RequirePrivilege. It writes the
// error response itself and returns false when the request must stop.
func (h *Handler) authorize(c *pine.Ctx, table string, a access) (registry.Resource, bool) {
	res, ok := registry.Lookup(table)
	if !ok {
		_ = h.Error(c, apierr.CodeFileResourceUnsupported)
		return registry.Resource{}, false
	}
	if h.rbac == nil {
		return res, true
	}
	claims, ok := middlewares.CurrentUser(c)
	if !ok {
		_ = h.Error(c, apierr.CodeUnauthenticated)
		return res, false
	}
	if claims.IsSuperAdmin {
		return res, true
	}
	priv := res.Read
	if a == write {
		priv = res.Write
	}
	if priv == "" {
		return res, true // any signed-in user (e.g. reading the installation logo)
	}
	if claims.IsExtension() {
		for _, p := range claims.Privileges {
			if p == priv || (a == read && slices.Contains(res.ReadAlso, p)) {
				return res, true
			}
		}
		_ = h.Error(c, apierr.CodeForbidden)
		return res, false
	}
	candidates := []string{priv}
	if a == read {
		candidates = append(candidates, res.ReadAlso...)
	}
	allowed := false
	for _, p := range candidates {
		ok, err := h.rbac.HasPrivilege(c.Context(), claims.RoleID, p)
		if err != nil {
			_ = h.Error(c, apierr.CodeInternal, err)
			return res, false
		}
		if ok {
			allowed = true
			break
		}
	}
	if !allowed {
		_ = h.Error(c, apierr.CodeForbidden)
		return res, false
	}
	return res, true
}
