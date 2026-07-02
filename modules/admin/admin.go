package admin

import (
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/handlers"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/privileges"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/repo"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	auth      module.AuthDeps
	jwtSecret string
	tokenTTL  time.Duration
}

var _ Service = (*Module)(nil)

func New(deps module.Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB),
		auth:       deps.Auth,
		jwtSecret:  deps.Auth.JWTSecret,
		tokenTTL:   deps.Auth.TokenTTL,
	}
}

func (m *Module) Name() string { return "admin" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.jwtSecret, m.tokenTTL, m.auth.SuperAdminEmail)

	public := v1.Group("/admin")
	public.Post("/login", h.Login)
	public.Post("/logout", h.Logout)

	users := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageUsers))
	users.Post("/users", h.CreateUser)

	roles := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageRoles))
	roles.Post("/roles/:id/privileges", h.GrantPrivilege)
	roles.Delete("/roles/:id/privileges/:privilege", h.RevokePrivilege)

	resources := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageResourceAccess))
	resources.Post("/resources/:table/:id/restrict", h.RestrictResource)
	resources.Delete("/resources/:table/:id/restrict", h.UnrestrictResource)
	resources.Post("/resources/:table/:id/access-grants", h.GrantResourceAccess)
	resources.Delete("/resources/:table/:id/access-grants/:userId", h.RevokeResourceAccess)
}

// RegisterAPIRoutes exposes management operations on /v1/api/admin/... for
// the CLI and future SDKs. The API-key middleware (applied by the v1api group
// in cmd/server.go) sets IsSuperAdmin=true in claims, so all RequirePrivilege
// guards are naturally bypassed — the API key is the gate, not role privileges.
// The same handler functions serve both this and the JWT-gated /v1/admin/...
// routes with zero code duplication.
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.jwtSecret, m.tokenTTL, m.auth.SuperAdminEmail)
	g := v1api.Group("/admin")
	g.Post("/users", h.CreateUser)
	g.Post("/roles/:id/privileges", h.GrantPrivilege)
	g.Delete("/roles/:id/privileges/:privilege", h.RevokePrivilege)
	g.Post("/resources/:table/:id/restrict", h.RestrictResource)
	g.Delete("/resources/:table/:id/restrict", h.UnrestrictResource)
	g.Post("/resources/:table/:id/access-grants", h.GrantResourceAccess)
	g.Delete("/resources/:table/:id/access-grants/:userId", h.RevokeResourceAccess)
}
