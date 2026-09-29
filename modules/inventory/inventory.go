package inventory

import (
	"context"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/inventory/handlers"
	"github.com/tabibumrs/tabibu-server/modules/inventory/messaging"
	"github.com/tabibumrs/tabibu-server/modules/inventory/privileges"
	"github.com/tabibumrs/tabibu-server/modules/inventory/repo"
	"github.com/tabibumrs/tabibu-server/modules/orders"
	"github.com/tabibumrs/tabibu-server/pkg/broker"

	_ "github.com/tabibumrs/tabibu-server/modules/inventory/privileges"
)

type Service = repo.Repository

type Deps struct {
	Orders orders.Service
}

type Module struct {
	repo.Repository
	auth      module.AuthDeps
	messaging *messaging.Manager
}

var _ Service = (*Module)(nil)

func New(deps module.Deps, d Deps) *Module {
	r := repo.New(deps.DB, d.Orders)
	return &Module{
		Repository: r,
		auth:       deps.Auth,
		messaging:  messaging.New(r, deps.Broker),
	}
}

func (m *Module) Name() string { return "inventory" }

func (m *Module) Service() Service { return m.Repository }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.messaging)

	write := v1.Group("/inventory", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	write.Post("/items", h.CreateInventoryItem)
	write.Post("/items/:id/batches", h.CreateBatch)
	write.Post("/items/:id/adjustments", h.AdjustStock)
	write.Post("/dispenses", h.CreateDispense)

	read := v1.Group("/inventory", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	read.Get("/items", h.ListInventoryItems)
	read.Get("/items/:id", h.GetInventoryItem)
}

// RegisterSubscriptions implements module.SubscribingModule — this is a
// real, immediately-consumed subscription (unlike orders' still-dormant
// one): it's what actually applies a recorded dispense's stock effect.
func (m *Module) RegisterSubscriptions(ctx context.Context, b broker.Broker) {
	if err := m.messaging.Subscribe(ctx, b); err != nil {
		logger.Error("inventory: failed to register subscriptions: " + err.Error())
	}
}
