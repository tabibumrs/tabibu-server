package clinical

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/clinical/handlers"
	"github.com/tabibumrs/tabibu-server/modules/clinical/privileges"
	"github.com/tabibumrs/tabibu-server/modules/clinical/repo"
	"github.com/tabibumrs/tabibu-server/modules/concepts"
	"github.com/tabibumrs/tabibu-server/modules/visits"

	_ "github.com/tabibumrs/tabibu-server/modules/clinical/privileges"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	auth module.AuthDeps
}

var _ Service = (*Module)(nil)

// Deps holds this module's own cross-module Service dependencies, following
// design.md §4's convention — the same shape as a module's Config struct,
// just carrying Service interfaces instead of scalar settings. Adding a new
// dependency is one new field here, never a constructor rename.
type Deps struct {
	Concepts concepts.Service
	Visits   visits.Service
}

func New(deps module.Deps, d Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB, d.Concepts, d.Visits),
		auth:       deps.Auth,
	}
}

func (m *Module) Name() string { return "clinical" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository)

	write := v1.Group("/encounters", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	write.Post("/:id/vitals", h.RecordVitals)

	read := v1.Group("/encounters", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	read.Get("/:id/vitals", h.GetVitals)

	vitals := v1.Group("/vitals", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	vitals.Get("/", h.ListVitals) // ?patient_id= — see ListVitalsFilters

	patientsWrite := v1.Group("/patients", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	patientsWrite.Post("/:id/allergies", h.RecordAllergy)
	patientsWrite.Post("/:id/conditions", h.RecordCondition)
	patientsWrite.Post("/:id/documents", h.CreateClinicalDocument)

	patientsRead := v1.Group("/patients", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	patientsRead.Get("/:id/allergies", h.ListAllergies)
	patientsRead.Get("/:id/conditions", h.ListPatientConditions)
	patientsRead.Get("/:id/documents", h.ListClinicalDocuments)

	allergiesWrite := v1.Group("/allergies", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	allergiesWrite.Put("/:id", h.UpdateAllergy)
	allergiesWrite.Delete("/:id", h.VoidAllergy)

	conditionsWrite := v1.Group("/conditions", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	conditionsWrite.Put("/:id", h.UpdatePatientCondition)
	conditionsWrite.Delete("/:id", h.VoidPatientCondition)

	documentsRead := v1.Group("/documents", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	documentsRead.Get("/:id", h.GetClinicalDocument)

	documentsWrite := v1.Group("/documents", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	documentsWrite.Put("/:id", h.UpdateClinicalDocument)
	documentsWrite.Delete("/:id", h.VoidClinicalDocument)
}

func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository)
	g := v1api.Group("/encounters")
	g.Post("/:id/vitals", h.RecordVitals)
	g.Get("/:id/vitals", h.GetVitals)

	v1api.Group("/vitals").Get("/", h.ListVitals)

	patients := v1api.Group("/patients")
	patients.Post("/:id/allergies", h.RecordAllergy)
	patients.Get("/:id/allergies", h.ListAllergies)
	patients.Post("/:id/conditions", h.RecordCondition)
	patients.Get("/:id/conditions", h.ListPatientConditions)
	patients.Post("/:id/documents", h.CreateClinicalDocument)
	patients.Get("/:id/documents", h.ListClinicalDocuments)

	allergies := v1api.Group("/allergies")
	allergies.Put("/:id", h.UpdateAllergy)
	allergies.Delete("/:id", h.VoidAllergy)

	conditions := v1api.Group("/conditions")
	conditions.Put("/:id", h.UpdatePatientCondition)
	conditions.Delete("/:id", h.VoidPatientCondition)

	documents := v1api.Group("/documents")
	documents.Get("/:id", h.GetClinicalDocument)
	documents.Put("/:id", h.UpdateClinicalDocument)
	documents.Delete("/:id", h.VoidClinicalDocument)
}
