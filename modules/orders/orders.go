package orders

import (
	"context"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/concepts"
	"github.com/tabibumrs/tabibu-server/modules/inventory"
	"github.com/tabibumrs/tabibu-server/modules/orders/handlers"
	"github.com/tabibumrs/tabibu-server/modules/orders/messaging"
	"github.com/tabibumrs/tabibu-server/modules/orders/privileges"
	"github.com/tabibumrs/tabibu-server/modules/orders/repo"
	"github.com/tabibumrs/tabibu-server/modules/patients"
	"github.com/tabibumrs/tabibu-server/modules/visits"
	"github.com/tabibumrs/tabibu-server/pkg/broker"

	_ "github.com/tabibumrs/tabibu-server/modules/orders/privileges"
)

type Service = repo.Repository

// Deps holds this module's own cross-module Service dependencies, following
// design.md §4's convention.
type Deps struct {
	Patients  patients.Service
	Visits    visits.Service
	Concepts  concepts.Service
	Inventory inventory.Service
}

type Module struct {
	repo.Repository
	auth      module.AuthDeps
	messaging *messaging.Manager
}

var _ Service = (*Module)(nil)

func New(deps module.Deps, d Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB, d.Patients, d.Visits, d.Concepts, d.Inventory),
		auth:       deps.Auth,
		messaging:  messaging.New(deps.Broker),
	}
}

func (m *Module) Name() string { return "orders" }

// Service returns the cross-module read interface. Other modules depend on
// this, never on *Module directly.
func (m *Module) Service() Service { return m.Repository }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.messaging)

	write := v1.Group("/orders", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	write.Post("/", h.CreateOrder)
	write.Put("/:id", h.UpdateOrder)
	write.Delete("/:id", h.VoidOrder)

	read := v1.Group("/orders", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	read.Get("/", h.ListOrders) // ?patient_id=/?encounter_id=/?department_id=/?station_id=/?status=/?payment_status=/?has_drug_order= — see ListOrdersFilters
	read.Get("/:id", h.GetOrder)
}

// RegisterAPIRoutes implements module.APIModule — exposes the same handlers
// under /v1/api/orders for the CLI (API-key auth instead of JWT, no
// privilege-group split: the API key itself is the authorization boundary).
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.messaging)
	g := v1api.Group("/orders")
	g.Post("/", h.CreateOrder)
	g.Put("/:id", h.UpdateOrder)
	g.Delete("/:id", h.VoidOrder)
	g.Get("/", h.ListOrders)
	g.Get("/:id", h.GetOrder)
}

// RegisterSubscriptions implements module.SubscribingModule — currently a
// no-op consumer of this module's own topic, scaffolding for future
// pharmacy/lab consumers.
func (m *Module) RegisterSubscriptions(ctx context.Context, b broker.Broker) {
	if err := m.messaging.Subscribe(ctx, b); err != nil {
		logger.Error("orders: failed to register subscriptions: " + err.Error())
	}
}
