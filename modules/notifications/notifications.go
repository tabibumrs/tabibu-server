package notifications

import (
	"context"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/config"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/notifications/cron"
	"github.com/tabibumrs/tabibu-server/modules/notifications/handlers"
	"github.com/tabibumrs/tabibu-server/modules/notifications/messaging"
	"github.com/tabibumrs/tabibu-server/modules/notifications/repo"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
	pkgcron "github.com/tabibumrs/tabibu-server/pkg/cron"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"
)

// Service is the cross-module contract for notification data access.
type Service = repo.Repository

type Module struct {
	repo.Repository
	messaging           *messaging.Manager
	cron                *cron.Manager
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
func New(deps module.Deps, hub *realtime.Hub, cfg config.NotificationsConfig) *Module {
	r := repo.New(deps.DB)
	return &Module{
		Repository:          r,
		messaging:           messaging.New(r, deps.Email, deps.SMS, deps.Push, deps.Realtime),
		cron:                cron.New(r, deps.Email),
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

	inbox := v1.Group("/notifications", m.auth.Middleware)
	inbox.Get("/", h.ListInbox) // ?unread=true&type=
	inbox.Get("/unread-count", h.UnreadCount)
	inbox.Put("/read-all", h.MarkAllRead)
	inbox.Put("/:id/read", h.MarkRead)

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
	r.Register("Notification escalation", m.cron.EscalationJob(m.escalationThreshold, m.escalationInterval))
}
