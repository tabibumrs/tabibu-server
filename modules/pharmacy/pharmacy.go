package pharmacy

import (
	"context"

	"github.com/BryanMwangi/pine"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/pharmacy/messaging"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
)

type Module struct {
	messaging *messaging.Manager
}

func New(deps module.Deps) *Module {
	return &Module{messaging: messaging.New()}
}

func (m *Module) Name() string { return "pharmacy" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {}

// RegisterSubscriptions implements module.SubscribingModule.
func (m *Module) RegisterSubscriptions(ctx context.Context, b broker.Broker) {
	if err := m.messaging.Subscribe(ctx, b); err != nil {
		panic("pharmacy: failed to register subscriptions: " + err.Error())
	}
}
