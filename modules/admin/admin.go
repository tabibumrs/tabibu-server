package admin

import (
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/limiter"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/admin/handlers"
	"github.com/tabibumrs/tabibu-server/modules/admin/privileges"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
)

// loginRateLimitMax/Window are hardcoded Tabibu security policy, not
// operator configuration — same rationale as pkg/auth.PasswordMinLength.
const (
	loginRateLimitMax    = 10
	loginRateLimitWindow = time.Minute
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	auth      module.AuthDeps
	jwtSecret string
	tokenTTL  time.Duration
	devMode   bool
}

var _ Service = (*Module)(nil)

func New(deps module.Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB),
		auth:       deps.Auth,
		jwtSecret:  deps.Auth.JWTSecret,
		tokenTTL:   deps.Auth.TokenTTL,
		devMode:    !deps.Dev,
	}
}

// SetRBAC backfills the RBAC checker built from this module after
// construction. cmd/server.go builds rbac.New(adminModule) using the module
// itself as the Store, so it can only exist after New returns — at which
// point deps.Auth was already copied by value, leaving m.auth.RBAC nil.
// Without this, any admin handler that consults m.auth.RBAC directly
// (bypassing the super_admin short-circuit in RequirePrivilege) panics on a
// nil checker.
func (m *Module) SetRBAC(rbac module.RBACChecker) { m.auth.RBAC = rbac }

func (m *Module) Name() string { return "admin" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.auth.RBAC, m.jwtSecret, m.tokenTTL, m.auth.SuperAdminEmail, m.devMode)

	// Login gets its own Group() call since it needs a different middleware
	// requirement (rate limiter, no auth) than the sibling /account group
	// below (auth middleware, no rate limiter) — §17 of design.md.
	loginGroup := v1.Group("/account", limiter.New(limiter.Config{
		MaxRequests: loginRateLimitMax,
		Window:      loginRateLimitWindow,
		ShowHeader:  true, // legitimate clients get X-RateLimit-* headers to back off intelligently
	}))
	loginGroup.Post("/login", h.Login)

	v1.Post("/account/logout", h.Logout)

	account := v1.Group("/account", m.auth.Middleware)
	account.Get("/:id", h.Account)
	account.Post("/:id/reset-password", h.ResetPassword)

	// Enum catalog is auth-gated only, no privilege check — it's static
	// reference data for rendering <select> options, not a protected resource.
	enumsGroup := v1.Group("/enums", m.auth.Middleware)
	enumsGroup.Get("/", h.ListEnums)

	viewUsers := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ViewUsers))
	viewUsers.Get("/users", h.ListUsers)
	viewUsers.Get("/users/:id", h.GetUser)
	viewUsers.Get("/users/by-email/:email", h.GetUserByEmail)
	viewUsers.Get("/users/by-username/:username", h.GetUserByUsername)

	manageUsers := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageUsers))
	manageUsers.Post("/users", h.CreateUser)
	manageUsers.Post("/users/full", h.CreateUserWithPerson)
	manageUsers.Put("/users/:id/active", h.SetUserActive)
	manageUsers.Post("/users/:id/unlock", h.UnlockUser)

	viewRoles := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ViewRoles))
	viewRoles.Get("/roles", h.ListRoles)
	viewRoles.Get("/roles/:id", h.GetRole)
	viewRoles.Get("/roles/:id/privileges", h.ListRolePrivileges)
	viewRoles.Get("/privileges", h.ListAllPrivileges)

	manageRoles := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageRoles))
	manageRoles.Post("/roles", h.CreateRole)
	manageRoles.Post("/roles/:id/privileges", h.GrantPrivilege)
	manageRoles.Post("/roles/:id/privileges/revoke", h.RevokePrivileges)
	manageRoles.Delete("/roles/:id/privileges/:privilege", h.RevokePrivilege)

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
	h := handlers.New(m.Repository, m.auth.RBAC, m.jwtSecret, m.tokenTTL, m.auth.SuperAdminEmail, m.devMode)
	g := v1api.Group("/admin")

	g.Get("/users", h.ListUsers)
	g.Get("/users/:id", h.GetUser)
	g.Get("/users/by-email/:email", h.GetUserByEmail)
	g.Get("/users/by-username/:username", h.GetUserByUsername)
	g.Post("/users", h.CreateUser)
	g.Post("/users/full", h.CreateUserWithPerson)
	g.Post("/users/:id/reset-password", h.ResetPassword)
	g.Put("/users/:id/active", h.SetUserActive)
	g.Post("/users/:id/unlock", h.UnlockUser)

	g.Get("/roles", h.ListRoles)
	g.Get("/roles/:id", h.GetRole)
	g.Get("/roles/:id/privileges", h.ListRolePrivileges)
	g.Get("/privileges", h.ListAllPrivileges)
	g.Post("/roles", h.CreateRole)
	g.Post("/roles/:id/privileges", h.GrantPrivilege)
	g.Post("/roles/:id/privileges/revoke", h.RevokePrivileges)
	g.Delete("/roles/:id/privileges/:privilege", h.RevokePrivilege)

	g.Post("/resources/:table/:id/restrict", h.RestrictResource)
	g.Delete("/resources/:table/:id/restrict", h.UnrestrictResource)
	g.Post("/resources/:table/:id/access-grants", h.GrantResourceAccess)
	g.Delete("/resources/:table/:id/access-grants/:userId", h.RevokeResourceAccess)

	v1api.Get("/enums", h.ListEnums)
}
