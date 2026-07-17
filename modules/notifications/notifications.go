package notifications

import (
	"context"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/notifications/handlers"
	"github.com/tabibumrs/tabibu-server/modules/notifications/messaging"
	"github.com/tabibumrs/tabibu-server/modules/notifications/repo"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
	pkgcron "github.com/tabibumrs/tabibu-server/pkg/cron"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"
)

// Service is the cross-module contract for notification data access.
type Service = repo.Repository

// Config holds notifications-specific settings. All fields have safe defaults —
// a zero-value Config is valid and will use the documented defaults.
type Config struct {
	// EscalationThreshold is how long a push/SMS notification must be unread
	// before it is escalated to email. Defaults to 12 hours.
	EscalationThreshold time.Duration

	// EscalationInterval is how often the escalation cron job runs. Defaults to 1 hour.
	EscalationInterval time.Duration
}

func (c Config) withDefaults() Config {
	if c.EscalationThreshold == 0 {
		c.EscalationThreshold = 12 * time.Hour
	}
	if c.EscalationInterval == 0 {
		c.EscalationInterval = time.Hour
	}
	return c
}

type Module struct {
	repo.Repository
	messaging           *messaging.Manager
	hub                 *realtime.Hub
	auth                module.AuthDeps
	escalationThreshold time.Duration
	escalationInterval  time.Duration
}

var _ Service = (*Module)(nil)

// New constructs the notifications module. hub is the shared realtime
// WebSocket registry (pkg/notify/realtime) — constructed once in
// cmd/server.go alongside the other cross-cutting deps and passed in
// explicitly (rather than through module.Deps) because, unlike
// deps.Realtime (the narrow notify.RealtimeSender interface used for
// dispatch), this module also needs the concrete *Hub to mount the
// WebSocket route itself. See design.md §15.
func New(deps module.Deps, hub *realtime.Hub, cfg Config) *Module {
	cfg = cfg.withDefaults()
	r := repo.New(deps.DB)
	return &Module{
		Repository:          r,
		messaging:           messaging.New(r, deps.Email, deps.SMS, deps.Push, deps.Realtime),
		hub:                 hub,
		auth:                deps.Auth,
		escalationThreshold: cfg.EscalationThreshold,
		escalationInterval:  cfg.EscalationInterval,
	}
}

func (m *Module) Name() string { return "notifications" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository)
	g := v1.Group("/notifications")
	g.Post("/device", h.RegisterDevice)

	// Auth is handled inside realtime.Handler itself via a manual ?token=
	// parse, not m.auth.Middleware — a browser cannot set headers on a
	// WebSocket handshake. Reachable by any authenticated user; the
	// generic-update/audit-log message types are individually
	// privilege-filtered per connection at delivery time (design.md §15).
	g.Get("/realtime/ws", realtime.Handler(m.hub, m.auth.RBAC, m.auth.JWTSecret))
}

// RegisterSubscriptions implements module.SubscribingModule.
// m.messaging.Subscribe already retries internally with staggered backoff
// (broker.SubscribeWithRetry) — this is the final failure path after every
// attempt has been exhausted, so it's logged, not panicked: a broker outage
// at boot should degrade (this module's events silently stop being consumed)
// rather than take the whole server down.
func (m *Module) RegisterSubscriptions(ctx context.Context, b broker.Broker) {
	if err := m.messaging.Subscribe(ctx, b); err != nil {
		logger.Error("notifications: failed to register subscriptions: " + err.Error())
	}
}

// RegisterJobs implements module.CronModule.
func (m *Module) RegisterJobs(r *pkgcron.Runner) {
	r.Register(m.messaging.EscalationJob(m.escalationThreshold, m.escalationInterval))
}
