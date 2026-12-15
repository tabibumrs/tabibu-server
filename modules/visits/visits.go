package visits

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/concepts"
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
	Concepts concepts.Service
}

func New(deps module.Deps, d Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB, d.Patients, d.Concepts),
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
	write.Put("/:id", h.UpdateVisit)
	write.Delete("/:id", h.VoidVisit)

	read := v1.Group("/visits", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	read.Get("/", h.ListVisits) // ?patient_id=/?patient_query=/?patient_identifier=/... — see ListVisitsFilters
	read.Get("/types", h.ListVisitTypes)
	read.Get("/:id", h.GetVisit)

	encWrite := v1.Group("/encounters", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	encWrite.Put("/:id", h.UpdateEncounter)
	encWrite.Delete("/:id", h.VoidEncounter)
	encWrite.Post("/types", h.CreateEncounterType)
	encWrite.Put("/types/:id", h.UpdateEncounterType)
	encWrite.Delete("/types/:id", h.RetireEncounterType)
	encWrite.Post("/roles", h.CreateEncounterRole)
	encWrite.Post("/:id/diagnoses", h.CreateEncounterDiagnosis)
	encWrite.Post("/:id/providers", h.AddEncounterProvider)

	encRead := v1.Group("/encounters", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	encRead.Get("/", h.ListEncounters) // ?patient_id=/?visit_id=/... — see ListEncountersFilters
	encRead.Get("/types", h.ListEncounterTypes)
	encRead.Get("/roles", h.ListEncounterRoles)
	encRead.Get("/:id", h.GetEncounter)
	encRead.Get("/:id/diagnoses", h.ListEncounterDiagnoses)
	encRead.Get("/:id/providers", h.ListEncounterProviders)

	diagnosesWrite := v1.Group("/diagnoses", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	diagnosesWrite.Put("/:id", h.UpdateEncounterDiagnosis)
	diagnosesWrite.Delete("/:id", h.VoidEncounterDiagnosis)

	providersWrite := v1.Group("/providers", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	providersWrite.Delete("/:id", h.RemoveEncounterProvider)

	apptWrite := v1.Group("/appointments", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	apptWrite.Post("/", h.CreateAppointment)
	apptWrite.Put("/:id", h.UpdateAppointment)
	apptWrite.Delete("/:id", h.VoidAppointment)
	apptWrite.Post("/:id/check-in", h.CheckInAppointment)

	apptRead := v1.Group("/appointments", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	apptRead.Get("/", h.ListAppointments) // ?from=&to=/?department_id=/?status=/?include=patient
	apptRead.Get("/:id", h.GetAppointment)

	patientsRead := v1.Group("/patients", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	patientsRead.Get("/:id/diagnoses", h.ListPatientDiagnoses)
}

func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository)

	v := v1api.Group("/visits")
	v.Post("/", h.CreateVisit)
	v.Post("/:id/encounters", h.CreateEncounter)
	v.Get("/", h.ListVisits)
	v.Get("/types", h.ListVisitTypes)
	v.Get("/:id", h.GetVisit)
	v.Put("/:id", h.UpdateVisit)
	v.Delete("/:id", h.VoidVisit)

	a := v1api.Group("/appointments")
	a.Get("/", h.ListAppointments)
	a.Post("/", h.CreateAppointment)
	a.Get("/:id", h.GetAppointment)
	a.Put("/:id", h.UpdateAppointment)
	a.Delete("/:id", h.VoidAppointment)
	a.Post("/:id/check-in", h.CheckInAppointment)

	e := v1api.Group("/encounters")
	e.Get("/", h.ListEncounters)
	e.Get("/types", h.ListEncounterTypes)
	e.Post("/types", h.CreateEncounterType)
	e.Put("/types/:id", h.UpdateEncounterType)
	e.Delete("/types/:id", h.RetireEncounterType)
	e.Get("/roles", h.ListEncounterRoles)
	e.Post("/roles", h.CreateEncounterRole)
	e.Get("/:id", h.GetEncounter)
	e.Put("/:id", h.UpdateEncounter)
	e.Delete("/:id", h.VoidEncounter)
	e.Post("/:id/diagnoses", h.CreateEncounterDiagnosis)
	e.Get("/:id/diagnoses", h.ListEncounterDiagnoses)
	e.Post("/:id/providers", h.AddEncounterProvider)
	e.Get("/:id/providers", h.ListEncounterProviders)

	d := v1api.Group("/diagnoses")
	d.Put("/:id", h.UpdateEncounterDiagnosis)
	d.Delete("/:id", h.VoidEncounterDiagnosis)

	pr := v1api.Group("/providers")
	pr.Delete("/:id", h.RemoveEncounterProvider)

	patients := v1api.Group("/patients")
	patients.Get("/:id/diagnoses", h.ListPatientDiagnoses)
}
