package patients

import (
	"context"

	"github.com/BryanMwangi/pine"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/handlers"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/messaging"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
)

// Service is the cross-module contract for patient data access.
// It is a direct alias of repo.Repository — adding a method to repo.Repository
// automatically extends this contract.
type Service = repo.Repository

type Module struct {
	repo      repo.Repository
	messaging *messaging.Manager
}

var _ Service = (*Module)(nil) // compile-time: Module must satisfy Service

func New(deps module.Deps) *Module {
	return &Module{
		repo:      repo.New(deps.DB),
		messaging: messaging.New(deps.Broker, deps.Email, deps.SMS),
	}
}

func (m *Module) Name() string { return "patients" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.repo, m.messaging)
	g := v1.Group("/patients")
	g.Post("/", h.Register)
	g.Get("/:id", h.Get)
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
func (m *Module) Service() Service { return m.repo }

// GetPatient satisfies the Service (repo.Repository) interface so *Module
// can be used wherever a Service is expected.
func (m *Module) GetPatient(ctx context.Context, id string) (models.Patient, error) {
	return m.repo.GetPatient(ctx, id)
}

// Register satisfies the Service (repo.Repository) interface.
func (m *Module) Register(ctx context.Context, req models.RegisterRequest) (models.Patient, error) {
	return m.repo.Register(ctx, req)
}
