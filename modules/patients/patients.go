package patients

import (
	"context"

	"github.com/BryanMwangi/pine"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/patients/handlers"
	"github.com/tabibumrs/tabibu-server/modules/patients/messaging"
	"github.com/tabibumrs/tabibu-server/modules/patients/privileges"
	"github.com/tabibumrs/tabibu-server/modules/patients/repo"
	"github.com/tabibumrs/tabibu-server/modules/persons"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"
)

// Service is the cross-module contract for patient data access.
// It is a direct alias of repo.Repository — adding a method to repo.Repository
// automatically extends this contract.
type Service = repo.Repository

// Deps holds this module's cross-module Service dependencies (design.md §4).
// persons.New must run before patients.New so Persons is available here —
// cmd/server.go already constructs persons before patients.
type Deps struct {
	Persons persons.Service
}

type Module struct {
	repo.Repository
	messaging *messaging.Manager
	auth      module.AuthDeps
}

var _ Service = (*Module)(nil) // compile-time: Module must satisfy Service

func New(deps module.Deps, d Deps) *Module {
	// Realtime broadcast: any client connected with patients:read AND passing
	// the per-record ACL check (resourceTable "patients" — the update carries
	// the full patient, so an individually-restricted record must not reach
	// someone without an explicit grant, the same check GET /patients/:id
	// already enforces) receives a type:"update" envelope on
	// messaging.TopicPatientUpdates — see PublishPatientRegistered. Registering
	// here, not in RegisterSubscriptions, matches RegisterBroadcastTopics' own
	// documented call site (design.md §22 item 2) — it just records the
	// topic/privileges/table triple, no broker needed yet.
	realtime.RegisterBroadcastTopics(realtime.BroadcastTopic{
		Topic:              messaging.TopicPatientUpdates,
		RequiredPrivileges: []string{privileges.ViewPatients},
		ResourceTable:      "patients",
	})

	r := repo.New(deps.DB, d.Persons)
	return &Module{
		Repository: r,
		messaging:  messaging.New(r, deps.Broker),
		auth:       deps.Auth,
	}
}

func (m *Module) Name() string { return "patients" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.messaging, m.auth.RBAC)

	writeGroup := v1.Group("/patients", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ManagePatients))
	writeGroup.Post("/", h.RegisterPatient)
	writeGroup.Post("/:id/identifiers", h.CreateIdentifier)
	writeGroup.Put("/:id/identifiers/:identifierId", h.UpdateIdentifier)
	writeGroup.Post("/:id/queue", h.CreateQueueEntry)
	writeGroup.Put("/:id/queue/:queueId", h.UpdateQueueEntry)
	writeGroup.Put("/:id", h.UpdatePatient)
	writeGroup.Delete("/:id", h.VoidPatient)
	writeGroup.Delete("/:id/identifiers/:identifierId", h.VoidIdentifier)

	readGroup := v1.Group("/patients", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.ViewPatients))
	readGroup.Get("/", h.ListPatients)
	readGroup.Get("/identifier-types", h.ListIdentifierTypes) // before /:id — literal path must win over the wildcard
	readGroup.Get("/queue", h.ListQueueEntries)               // before /:id — literal path must win over the wildcard
	readGroup.Get("/:id", h.GetPatient)
	readGroup.Get("/:id/identifiers", h.ListIdentifiers)
}

func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.messaging, m.auth.RBAC)
	g := v1api.Group("/patients")
	g.Get("/", h.ListPatients)
	g.Get("/identifier-types", h.ListIdentifierTypes) // before /:id — literal path must win over the wildcard
	g.Get("/queue", h.ListQueueEntries)               // before /:id — literal path must win over the wildcard
	g.Get("/:id", h.GetPatient)
	g.Get("/:id/identifiers", h.ListIdentifiers)
	g.Post("/", h.RegisterPatient)
	g.Post("/:id/identifiers", h.CreateIdentifier)
	g.Put("/:id/identifiers/:identifierId", h.UpdateIdentifier)
	g.Post("/:id/queue", h.CreateQueueEntry)
	g.Put("/:id/queue/:queueId", h.UpdateQueueEntry)
	g.Put("/:id", h.UpdatePatient)
	g.Delete("/:id", h.VoidPatient)
	g.Delete("/:id/identifiers/:identifierId", h.VoidIdentifier)
}

// RegisterSubscriptions implements module.SubscribingModule — consumes
// persons.updates so a patient's demographics stay realtime-live even if
// edited through a path that only touches the linked Person row directly,
// not just the normal PUT /patients/:id one (design.md §22). cmd/server.go
// discovers this via a type assertion, same as every other SubscribingModule
// — no wiring needed there.
func (m *Module) RegisterSubscriptions(ctx context.Context, b broker.Broker) {
	if err := m.messaging.Subscribe(ctx, b); err != nil {
		logger.Error("patients: failed to register subscriptions: " + err.Error())
	}
}

// Service returns the cross-module read interface.
// Other modules depend on this, never on *Module directly.
func (m *Module) Service() Service { return m.Repository }
