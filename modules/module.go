package module

import (
	"context"

	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/db"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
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
