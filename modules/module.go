package module

import (
	"context"
	"time"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/db"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
	pkgcron "github.com/Nexus-Labs-254/Tabibu-Server/pkg/cron"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/storage"
)

// Deps holds every shared resource available to all modules.
// Each module uses only what it needs.
type Deps struct {
	DB        *db.DB
	Email     notify.EmailSender
	SMS       notify.SMSSender
	Push      notify.PushSender
	Store     storage.ObjectStore
	Broker    broker.Broker
	NetStatus *netstatus.Monitor
	Auth      AuthDeps
}

// RBACChecker matches pkg/rbac.Checker's public methods. Defined here, not in
// modules/admin, so middlewares and other modules depend on the interface
// only — never on the concrete admin.Module.
type RBACChecker interface {
	HasPrivilege(ctx context.Context, roleID int, privilege string) (bool, error)
	CanAccessResource(ctx context.Context, userID string, roleID int, isSuperAdmin bool, table, id string) (bool, error)
}

// AuthDeps is threaded through Deps so every module can gate its own routes
// without knowing about JWT secrets or the admin module directly.
// JWTSecret/TokenTTL are only needed by the admin module (to issue tokens on
// login) — every other module only ever consumes Middleware/RBAC.
type AuthDeps struct {
	Middleware      pine.Middleware // validates JWT, sets auth.Claims via Ctx.Locals
	RBAC            RBACChecker
	SuperAdminEmail string // compared against the authenticated user's email at login
	JWTSecret       string
	TokenTTL        time.Duration
}

// Module is implemented by every domain module in the system.
// RegisterRoutes receives the versioned group (e.g. /v1) and mounts the
// module's routes as a sub-group beneath it.
type Module interface {
	Name() string
	RegisterRoutes(group *pine.Group)
}

// SubscribingModule is implemented by modules that consume broker topics.
// It is intentionally separate from Module so that modules with no broker
// subscriptions are not forced to implement it.
// cmd registers subscriptions by checking if a Module also satisfies this interface.
type SubscribingModule interface {
	RegisterSubscriptions(ctx context.Context, b broker.Broker)
}

// CronModule is implemented by modules that need periodic background work.
// cmd.go discovers it via type assertion and registers all jobs before calling
// Runner.Start — identical discovery pattern to SubscribingModule.
type CronModule interface {
	RegisterJobs(r *pkgcron.Runner)
}
