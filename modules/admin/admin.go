package admin

import (
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/limiter"
	"github.com/tabibumrs/tabibu-server/config"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	admincron "github.com/tabibumrs/tabibu-server/modules/admin/cron"
	"github.com/tabibumrs/tabibu-server/modules/admin/handlers"
	"github.com/tabibumrs/tabibu-server/modules/admin/messaging"
	"github.com/tabibumrs/tabibu-server/modules/admin/privileges"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/modules/persons"
	pkgcron "github.com/tabibumrs/tabibu-server/pkg/cron"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"
)

// loginRateLimitMax/Window are hardcoded Tabibu security policy, not
// operator configuration — same rationale as pkg/auth.PasswordMinLength.
const (
	loginRateLimitMax    = 10
	loginRateLimitWindow = time.Minute
)

type Service = repo.Repository

// Config holds admin-specific settings threaded from the top-level config.
type Config struct {
	// LogLocation is the directory containing tabibu-server.log and
	// tabibu-access.log — same value cmd/server.go passes to
	// logger.Init/logging.New. Backs LogsWS and the log backup cron job.
	// Borrowed from config.ServerConfig rather than admin-owned (design.md §10).
	LogLocation string
	// DBURL is pg_dump's target DSN, borrowed from config.DBConfig.URL for
	// the same reason as LogLocation above.
	DBURL string
	// BackupConfig is admin-owned outright — the two opt-in backup cron
	// jobs' settings.
	config.BackupConfig
}

// Deps holds this module's cross-module Service dependencies (design.md §4).
// persons.New must run before admin.New so Persons is available here —
// cmd/server.go backfills persons.Module's own RBAC dependency afterward via
// persons.Module.SetRBAC, breaking what would otherwise be a construction
// cycle (see that method's doc comment).
type Deps struct {
	Persons persons.Service
}

type Module struct {
	repo.Repository
	messaging   *messaging.Manager
	cron        *admincron.Manager
	auth        module.AuthDeps
	jwtSecret   string
	tokenTTL    time.Duration
	logLocation string

	dbBackupEnabled   bool
	dbBackupInterval  time.Duration
	logBackupEnabled  bool
	logBackupInterval time.Duration
}

var _ Service = (*Module)(nil)

func New(deps module.Deps, cfg Config, d Deps) *Module {
	// Reserved for when pkg/audit exists (design.md §22 item 4, docs/roadmap.md
	// Phase 4) — registering the topic now costs nothing since it stays
	// inert until a real writer calls broker.Publish("audit.logged", ...).
	// EnvelopeType is TypeAuditLog so clients can tell it apart from an
	// ordinary update; no ResourceTable, since audit rows aren't
	// individually restrictable.
	realtime.RegisterBroadcastTopics(
		realtime.BroadcastTopic{
			Topic:              messaging.TopicAuditLogged,
			RequiredPrivileges: []string{privileges.ViewAuditLogs},
			EnvelopeType:       realtime.TypeAuditLog,
		},
		realtime.BroadcastTopic{
			Topic:              messaging.TopicUserUpdates,
			RequiredPrivileges: []string{privileges.ViewUsers},
			ResourceTable:      "users",
		},
		realtime.BroadcastTopic{
			Topic:              messaging.TopicRoleUpdates,
			RequiredPrivileges: []string{privileges.ViewRoles},
			ResourceTable:      "roles",
		},
	)

	r := repo.New(deps.DB, d.Persons)
	return &Module{
		Repository:  r,
		messaging:   messaging.New(deps.Broker),
		cron:        admincron.New(r, deps.Store, cfg.DBURL, cfg.LogLocation, cfg.BackupConfig),
		auth:        deps.Auth,
		jwtSecret:   deps.Auth.JWTSecret,
		tokenTTL:    deps.Auth.TokenTTL,
		logLocation: cfg.LogLocation,

		dbBackupEnabled:   cfg.DBBackupEnabled,
		dbBackupInterval:  cfg.DBBackupInterval,
		logBackupEnabled:  cfg.LogBackupEnabled,
		logBackupInterval: cfg.LogBackupInterval,
	}
}

// RegisterJobs implements module.CronModule. Both backup jobs are opt-in
// and only registered when their Enabled flag is set — a static config
// flag known at registration time, so there's no reason to schedule a job
// that would just tick and no-op forever.
func (m *Module) RegisterJobs(r *pkgcron.Runner) {
	if m.dbBackupEnabled {
		r.Register("Database backup", m.cron.DBBackupJob(m.dbBackupInterval))
	}
	if m.logBackupEnabled {
		r.Register("Log backup", m.cron.LogBackupJob(m.logBackupInterval))
	}
}

// SetRBAC backfills the RBAC checker after construction — rbac.New(adminModule)
// needs the module as its Store, so it can only exist after New returns,
// leaving m.auth.RBAC nil until this runs. Without it, a handler consulting
// m.auth.RBAC directly (bypassing RequirePrivilege's super_admin
// short-circuit) panics on a nil checker.
func (m *Module) SetRBAC(rbac module.RBACChecker) { m.auth.RBAC = rbac }

func (m *Module) Name() string { return "admin" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.auth.RBAC, m.messaging, m.jwtSecret, m.tokenTTL, m.auth.SuperAdminEmail, m.logLocation)

	// Login gets its own Group() call since it needs a different middleware
	// requirement (rate limiter, no auth) than the sibling /account group
	// below (auth middleware, no rate limiter) — §17 of design.md.
	loginGroup := v1.Group("/account", limiter.New(limiter.Config{
		MaxRequests: loginRateLimitMax,
		Window:      loginRateLimitWindow,
		ShowHeader:  true,
	}))
	loginGroup.Post("/login", h.Login)

	v1.Post("/account/logout", h.Logout)

	// Literal paths before /:id, or /:id swallows them.
	account := v1.Group("/account", m.auth.Middleware)
	account.Get("/username-available", h.CheckUsernameAvailable)
	account.Get("/email-available", h.CheckEmailAvailable)
	account.Get("/:id", h.Account)
	account.Put("/:id", h.UpdateUser)
	account.Post("/:id/reset-password", h.ResetPassword)

	enumsGroup := v1.Group("/enums", m.auth.Middleware)
	enumsGroup.Get("/", h.ListEnums)

	// Auth-only, no privilege check — same rationale as /enums above: every
	// client app fetches this on startup to render a "department" <select>
	// wherever one is needed, regardless of the signed-in user's privileges.
	deptGroup := v1.Group("/admin", m.auth.Middleware)
	deptGroup.Get("/departments", h.ListDepartments)
	deptGroup.Get("/departments/:id", h.GetDepartment)
	deptGroup.Get("/installation", h.GetInstallation)

	manageInstallation := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageInstallation))
	manageInstallation.Put("/installation", h.UpdateInstallation)

	viewUsers := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ViewUsers))
	viewUsers.Get("/users", h.ListUsers)
	viewUsers.Get("/users/:id", h.GetUser) // ?by=username or ?by=email reuses this same route

	manageUsers := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageUsers))
	manageUsers.Post("/users", h.CreateUser)
	manageUsers.Post("/users/full", h.CreateUserWithPerson)
	manageUsers.Put("/users/:id/active", h.SetUserActive)
	manageUsers.Post("/users/:id/unlock", h.UnlockUser)
	manageUsers.Delete("/users/:id", h.RetireUser)

	viewRoles := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ViewRoles))
	viewRoles.Get("/roles", h.ListRoles)
	viewRoles.Get("/roles/:id", h.GetRole)
	viewRoles.Get("/roles/:id/privileges", h.ListRolePrivileges)
	viewRoles.Get("/privileges", h.ListAllPrivileges)

	manageRoles := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageRoles))
	manageRoles.Post("/roles", h.CreateRole)
	manageRoles.Put("/roles/:id", h.UpdateRole)
	manageRoles.Delete("/roles/:id", h.RetireRole)
	manageRoles.Post("/roles/:id/privileges", h.GrantPrivilege)
	manageRoles.Post("/roles/:id/privileges/revoke", h.RevokePrivileges)
	manageRoles.Delete("/roles/:id/privileges/:privilege", h.RevokePrivilege)

	manageDepartments := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageDepartments))
	manageDepartments.Post("/departments", h.CreateDepartment)
	manageDepartments.Put("/departments/:id", h.UpdateDepartment)
	manageDepartments.Delete("/departments/:id", h.RetireDepartment)

	resources := v1.Group("/admin", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManageResourceAccess))
	resources.Post("/resources/:table/:id/restrict", h.RestrictResource)
	resources.Delete("/resources/:table/:id/restrict", h.UnrestrictResource)
	resources.Post("/resources/:table/:id/access-grants", h.GrantResourceAccess)
	resources.Delete("/resources/:table/:id/access-grants/:userId", h.RevokeResourceAccess)

	// Admin observability sockets, both under /admin/metrics/. Neither
	// chains m.auth.Middleware — that middleware only reads the
	// Authorization header/cookie, but a browser cannot set headers on a
	// WebSocket handshake — so each does its own manual ?token= auth and
	// privilege check (handlers.authorizeWS, design.md §15 item 3).
	v1.Get("/admin/metrics/ws", h.MetricsWS)   // admin:system:view
	v1.Get("/admin/metrics/logs/ws", h.LogsWS) // admin:logs:view
}

// RegisterAPIRoutes exposes management operations on /v1/api/admin/... for
// the CLI and future SDKs. The API-key middleware (applied by the v1api group
// in cmd/server.go) sets IsSuperAdmin=true in claims, so all RequirePrivilege
// guards are naturally bypassed — the API key is the gate, not role privileges.
// The same handler functions serve both this and the JWT-gated /v1/admin/...
// routes with zero code duplication.
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.auth.RBAC, m.messaging, m.jwtSecret, m.tokenTTL, m.auth.SuperAdminEmail, m.logLocation)
	g := v1api.Group("/admin")

	g.Get("/users", h.ListUsers)
	g.Get("/users/:id", h.GetUser) // ?by=username or ?by=email reuses this same route
	g.Post("/users", h.CreateUser)
	g.Post("/users/full", h.CreateUserWithPerson)
	g.Post("/users/:id/reset-password", h.ResetPassword)
	g.Put("/users/:id/active", h.SetUserActive)
	g.Post("/users/:id/unlock", h.UnlockUser)
	g.Put("/users/:id", h.UpdateUser)
	g.Delete("/users/:id", h.RetireUser)

	g.Get("/roles", h.ListRoles)
	g.Get("/roles/:id", h.GetRole)
	g.Get("/roles/:id/privileges", h.ListRolePrivileges)
	g.Get("/privileges", h.ListAllPrivileges)
	g.Post("/roles", h.CreateRole)
	g.Put("/roles/:id", h.UpdateRole)
	g.Delete("/roles/:id", h.RetireRole)
	g.Post("/roles/:id/privileges", h.GrantPrivilege)
	g.Post("/roles/:id/privileges/revoke", h.RevokePrivileges)
	g.Delete("/roles/:id/privileges/:privilege", h.RevokePrivilege)

	g.Post("/resources/:table/:id/restrict", h.RestrictResource)
	g.Delete("/resources/:table/:id/restrict", h.UnrestrictResource)
	g.Post("/resources/:table/:id/access-grants", h.GrantResourceAccess)
	g.Delete("/resources/:table/:id/access-grants/:userId", h.RevokeResourceAccess)

	g.Get("/departments", h.ListDepartments)
	g.Get("/departments/:id", h.GetDepartment)
	g.Post("/departments", h.CreateDepartment)
	g.Put("/departments/:id", h.UpdateDepartment)
	g.Delete("/departments/:id", h.RetireDepartment)

	g.Get("/installation", h.GetInstallation)
	g.Put("/installation", h.UpdateInstallation)

	v1api.Get("/enums", h.ListEnums)
}
