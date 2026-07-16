package patients

import (
	"context"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/patients/handlers"
	"github.com/tabibumrs/tabibu-server/modules/patients/messaging"
	"github.com/tabibumrs/tabibu-server/modules/patients/privileges"
	"github.com/tabibumrs/tabibu-server/modules/patients/repo"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
)

// Service is the cross-module contract for patient data access.
// It is a direct alias of repo.Repository — adding a method to repo.Repository
// automatically extends this contract.
type Service = repo.Repository

type Module struct {
	repo.Repository
	messaging *messaging.Manager
	auth      module.AuthDeps
}

var _ Service = (*Module)(nil) // compile-time: Module must satisfy Service

func New(deps module.Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB),
		messaging:  messaging.New(deps.Broker, deps.Email, deps.SMS),
		auth:       deps.Auth,
	}
}

func (m *Module) Name() string { return "patients" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.messaging, m.auth.RBAC)

	writeGroup := v1.Group("/patients", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	writeGroup.Post("/", h.Register)
	writeGroup.Post("/:id/identifiers", h.CreateIdentifier)
	writeGroup.Post("/:id/queue", h.CreateQueueEntry)
	writeGroup.Delete("/:id", h.VoidPatient)
	writeGroup.Delete("/:id/identifiers/:identifierId", h.VoidIdentifier)

	readGroup := v1.Group("/patients", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	readGroup.Get("/", h.List)
	readGroup.Get("/:id", h.Get)
	readGroup.Get("/:id/identifiers", h.ListIdentifiers)
	readGroup.Get("/:id/queue", h.ListQueueEntries)
}

func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.messaging, m.auth.RBAC)
	g := v1api.Group("/patients")
	g.Get("/", h.List)
	g.Get("/:id", h.Get)
	g.Get("/:id/identifiers", h.ListIdentifiers)
	g.Get("/:id/queue", h.ListQueueEntries)
	g.Post("/", h.Register)
	g.Post("/:id/identifiers", h.CreateIdentifier)
	g.Post("/:id/queue", h.CreateQueueEntry)
	g.Delete("/:id", h.VoidPatient)
	g.Delete("/:id/identifiers/:identifierId", h.VoidIdentifier)
}

// RegisterSubscriptions implements module.SubscribingModule.
// The provided ctx controls the lifetime of all consumer goroutines.
func (m *Module) RegisterSubscriptions(ctx context.Context, b broker.Broker) {
	if err := m.messaging.Subscribe(ctx, b); err != nil {
		panic("patients: failed to register subscriptions: " + err.Error())
	}
}

// Service returns the cross-module read interface.
// Other modules depend on this, never on *Module directly.
func (m *Module) Service() Service { return m.Repository }
