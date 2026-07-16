package visits

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/patients"
	"github.com/tabibumrs/tabibu-server/modules/visits/handlers"
	"github.com/tabibumrs/tabibu-server/modules/visits/privileges"
	"github.com/tabibumrs/tabibu-server/modules/visits/repo"

	_ "github.com/tabibumrs/tabibu-server/modules/visits/privileges"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	auth module.AuthDeps
}

var _ Service = (*Module)(nil)

// Deps holds this module's own cross-module Service dependencies, following
// design.md §4's convention — the same shape as a module's Config struct
// (e.g. concepts.Config), just carrying Service interfaces instead of
// scalar settings. Adding a new dependency is one new field here, never a
// constructor rename.
type Deps struct {
	Patients patients.Service
}

func New(deps module.Deps, d Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB, d.Patients),
		auth:       deps.Auth,
	}
}

func (m *Module) Name() string { return "visits" }

// Service returns the cross-module read interface. Other modules depend on
// this, never on *Module directly.
func (m *Module) Service() Service { return m.Repository }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository)

	write := v1.Group("/visits", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	write.Post("/", h.CreateVisit)
	write.Post("/:id/encounters", h.CreateEncounter)
	write.Delete("/:id", h.VoidVisit)

	read := v1.Group("/visits", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	read.Get("/", h.ListVisitsForPatient) // ?patient_id=<uuid>
	read.Get("/:id", h.GetVisit)

	encWrite := v1.Group("/encounters", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	encWrite.Delete("/:id", h.VoidEncounter)

	encRead := v1.Group("/encounters", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	encRead.Get("/:id", h.GetEncounter)
}

func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository)

	v := v1api.Group("/visits")
	v.Post("/", h.CreateVisit)
	v.Post("/:id/encounters", h.CreateEncounter)
	v.Get("/", h.ListVisitsForPatient)
	v.Get("/:id", h.GetVisit)
	v.Delete("/:id", h.VoidVisit)

	e := v1api.Group("/encounters")
	e.Get("/:id", h.GetEncounter)
	e.Delete("/:id", h.VoidEncounter)
}
