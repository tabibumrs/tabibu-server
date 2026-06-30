package notifications

import (
	"context"
	"time"

	"github.com/BryanMwangi/pine"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/handlers"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/messaging"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
	pkgcron "github.com/Nexus-Labs-254/Tabibu-Server/pkg/cron"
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
	escalationThreshold time.Duration
	escalationInterval  time.Duration
}

var _ Service = (*Module)(nil)

func New(deps module.Deps, cfg Config) *Module {
	cfg = cfg.withDefaults()
	r := repo.New(deps.DB)
	return &Module{
		Repository:          r,
		messaging:           messaging.New(r, deps.Email, deps.SMS, deps.Push),
		escalationThreshold: cfg.EscalationThreshold,
		escalationInterval:  cfg.EscalationInterval,
	}
}

func (m *Module) Name() string { return "notifications" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository)
	g := v1.Group("/notifications")
	g.Post("/device", h.RegisterDevice)
}

// RegisterSubscriptions implements module.SubscribingModule.
func (m *Module) RegisterSubscriptions(ctx context.Context, b broker.Broker) {
	if err := m.messaging.Subscribe(ctx, b); err != nil {
		panic("notifications: failed to register subscriptions: " + err.Error())
	}
}

// RegisterJobs implements module.CronModule.
func (m *Module) RegisterJobs(r *pkgcron.Runner) {
	r.Register(m.messaging.EscalationJob(m.escalationThreshold, m.escalationInterval))
}
