package inventory

import (
	"context"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/files"
	"github.com/tabibumrs/tabibu-server/modules/inventory/handlers"
	"github.com/tabibumrs/tabibu-server/modules/inventory/messaging"
	"github.com/tabibumrs/tabibu-server/modules/inventory/privileges"
	"github.com/tabibumrs/tabibu-server/modules/inventory/repo"
	"github.com/tabibumrs/tabibu-server/pkg/broker"

	_ "github.com/tabibumrs/tabibu-server/modules/inventory/privileges"
)

type Service = repo.Repository

// Deps — inventory's only cross-module dependency is files.Service, for
// ?include=images on its catalog lists. (It used to depend on
// orders.Service; see create_dispense.go's own doc comment for why that's
// no longer needed — orders depends on inventory.Service now, not the
// reverse.)
type Deps struct {
	Files files.Service
}

type Module struct {
	repo.Repository
	auth      module.AuthDeps
	messaging *messaging.Manager
	files     files.Service
}

var _ Service = (*Module)(nil)

func New(deps module.Deps, d Deps) *Module {
	r := repo.New(deps.DB)
	return &Module{
		Repository: r,
		auth:       deps.Auth,
		messaging:  messaging.New(r, deps.Broker),
		files:      d.Files,
	}
}

func (m *Module) Name() string { return "inventory" }

func (m *Module) Service() Service { return m.Repository }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.messaging, m.files)

	write := v1.Group("/inventory", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	write.Post("/items", h.CreateInventoryItem)
	write.Post("/items/:id/batches", h.CreateBatch)
	write.Post("/items/:id/adjustments", h.AdjustStock)
	write.Post("/dispenses", h.CreateDispense)
	write.Post("/drugs", h.CreateDrug)
	write.Post("/orderables", h.CreateOrderable)

	read := v1.Group("/inventory", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	read.Get("/items", h.ListInventoryItems) // ?query=/?department_id=/?category=/?drug_id= — see ListInventoryItemsFilters
	read.Get("/items/:id", h.GetInventoryItem)
	read.Get("/drugs", h.ListDrugs)
	read.Get("/drugs/:id", h.GetDrug)
	read.Get("/orderables", h.ListOrderables)
	read.Get("/orderables/:id", h.GetOrderable)
}

// RegisterAPIRoutes implements module.APIModule — exposes the same handlers
// under /v1/api/inventory for the CLI (API-key auth instead of JWT, no
// privilege-group split: the API key itself is the authorization boundary).
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.messaging, m.files)
	g := v1api.Group("/inventory")
	g.Post("/items", h.CreateInventoryItem)
	g.Post("/items/:id/batches", h.CreateBatch)
	g.Post("/items/:id/adjustments", h.AdjustStock)
	g.Post("/dispenses", h.CreateDispense)
	g.Post("/drugs", h.CreateDrug)
	g.Post("/orderables", h.CreateOrderable)
	g.Get("/items", h.ListInventoryItems)
	g.Get("/items/:id", h.GetInventoryItem)
	g.Get("/drugs", h.ListDrugs)
	g.Get("/drugs/:id", h.GetDrug)
	g.Get("/orderables", h.ListOrderables)
	g.Get("/orderables/:id", h.GetOrderable)
}

// RegisterSubscriptions implements module.SubscribingModule — this is a
// real, immediately-consumed subscription (unlike orders' still-dormant
// one): it's what actually applies a recorded dispense's stock effect.
func (m *Module) RegisterSubscriptions(ctx context.Context, b broker.Broker) {
	if err := m.messaging.Subscribe(ctx, b); err != nil {
		logger.Error("inventory: failed to register subscriptions: " + err.Error())
	}
}
