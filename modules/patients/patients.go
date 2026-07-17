package patients

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/patients/handlers"
	"github.com/tabibumrs/tabibu-server/modules/patients/messaging"
	"github.com/tabibumrs/tabibu-server/modules/patients/privileges"
	"github.com/tabibumrs/tabibu-server/modules/patients/repo"
	"github.com/tabibumrs/tabibu-server/pkg/notify/realtime"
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
	// Realtime broadcast: any client connected with patients:read AND passing
	// the per-record ACL check (resourceTable "patients" — the update carries
	// the full patient, so an individually-restricted record must not reach
	// someone without an explicit grant, the same check GET /patients/:id
	// already enforces) receives a type:"update" envelope on
	// messaging.TopicPatientUpdates — see PublishPatientRegistered. Registering
	// here, not in RegisterSubscriptions, matches RegisterBroadcastTopic's own
	// documented call site (design.md §15 item 2) — it just records the
	// topic/privilege/table triple, no broker needed yet.
	realtime.RegisterBroadcastTopic(messaging.TopicPatientUpdates, privileges.Read, "patients")

	return &Module{
		Repository: repo.New(deps.DB),
		messaging:  messaging.New(deps.Broker),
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

// Note: patients no longer implements module.SubscribingModule — it doesn't
// consume any broker topic itself. Welcome email/SMS is now the notifications
// module's job (PublishPatientRegistered sends it a NotificationRequest,
// design.md §13); TopicPatientUpdates (design.md §22) has no subscriber in
// this module either, only the realtime hub (wired via RegisterBroadcastTopic
// in New() above, subscribed from cmd/server.go).

// Service returns the cross-module read interface.
// Other modules depend on this, never on *Module directly.
func (m *Module) Service() Service { return m.Repository }
