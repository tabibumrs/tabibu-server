package extension

import (
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/cron"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/handlers"
	extprivileges "github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/privileges"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/repo"
	pkgcron "github.com/Nexus-Labs-254/Tabibu-Server/pkg/cron"
	pkgextension "github.com/Nexus-Labs-254/Tabibu-Server/pkg/extension"

	_ "github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/privileges"
)

// Service is the cross-module contract for extension data access.
type Service = repo.Repository

// Config holds extension-specific settings threaded from the top-level config.
type Config struct {
	RegistryURL       string
	RegistryPublicKey string
	DevPaths          []string
}

// DevMode returns true when at least one local dev extension path is configured.
func (c Config) DevMode() bool { return len(c.DevPaths) > 0 }

type Module struct {
	repo.Repository
	auth    module.AuthDeps
	cfg     Config
	runtime pkgextension.ExtensionRuntime
}

var _ Service = (*Module)(nil)

func New(deps module.Deps, cfg Config, runtime pkgextension.ExtensionRuntime) *Module {
	m := &Module{
		Repository: repo.New(deps.DB),
		auth:       deps.Auth,
		cfg:        cfg,
		runtime:    runtime,
	}
	return m
}

func (m *Module) Name() string { return "extension" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.auth.RBAC, m.runtime, m.auth.JWTSecret, m.runtime.ExtJWTSecret(), m.cfg.DevMode())
	// Capability discovery — any authenticated user; RBAC filtering happens inside the handler.
	authed := v1.Group("", m.auth.Middleware)
	authed.Get("/capabilities", h.GetCapabilities)
	authed.Post("/actions/:id", h.InvokeAction)
	authed.Get("/extensions/:name/token", h.ExtToken)
	// Extension API keys must not authenticate any other route. The inline middleware
	// validates the key and stores the extension name in Locals.
	extauthed := v1.Group("/extensions", middlewares.AuthenticateExtAPIKey(m.runtime.ExtAPIKeyOwner))
	extauthed.Post("/:name/token", h.ExtToken)

	view := v1.Group("/extensions", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, extprivileges.ViewExtensions))
	view.Get("/", h.ListExtensions)
	view.Get("/:name", h.GetExtension)

	manage := v1.Group("/extensions", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, extprivileges.ManageExtensions))
	manage.Get("/:name/logs/ws", h.LogsWS)
	manage.Post("/", h.InstallExtension)
	manage.Post("/:name/reload", h.ReloadExtension)
	manage.Post("/:name/update", h.UpdateExtension)
	manage.Put("/:name/config", h.UpdateConfig)
	manage.Put("/:name/enabled", h.SetEnabled)
	manage.Delete("/:name", h.RemoveExtension)
	// UI reverse proxy — token is the extension JWT (from /token endpoint).
	// No additional auth middleware; the handler validates the JWT directly.
	v1.Get("/ui/:name/*", h.ProxyUI)
}

// RegisterAPIRoutes exposes extension management on /v1/api
// for the CLI. API-key auth sets IsSuperAdmin=true, so privilege checks pass.
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.auth.RBAC, m.runtime, m.auth.JWTSecret, m.runtime.ExtJWTSecret(), m.cfg.DevMode())

	// Capability endpoints available on the API-key path too (IsSuperAdmin=true → all caps returned).
	v1api.Get("/capabilities", h.GetCapabilities)
	v1api.Post("/actions/:id", h.InvokeAction)

	g := v1api.Group("/extensions")

	g.Get("/", h.ListExtensions)
	g.Get("/:name", h.GetExtension)
	g.Post("/", h.InstallExtension)
	g.Put("/:name/config", h.UpdateConfig)
	g.Put("/:name/enabled", h.SetEnabled)
	g.Post("/:name/reload", h.ReloadExtension)
	g.Post("/:name/update", h.UpdateExtension)
	g.Delete("/:name", h.RemoveExtension)
	// POST /:name/token handled in RegisterRoutes with extension-specific middleware.
}

// RegisterJobs implements module.CronModule.
// The auto-update job runs every 6 hours and is a no-op in dev mode or when
// RegistryURL is not configured.
func (m *Module) RegisterJobs(r *pkgcron.Runner) {
	r.Register(cron.AutoUpdateJob(m.Repository, cron.UpdaterConfig{
		RegistryURL:       m.cfg.RegistryURL,
		RegistryPublicKey: m.cfg.RegistryPublicKey,
		DevMode:           m.cfg.DevMode(),
	}, m.runtime, 6*time.Hour))
}
