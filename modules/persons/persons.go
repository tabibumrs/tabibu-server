package persons

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/persons/handlers"
	"github.com/tabibumrs/tabibu-server/modules/persons/messaging"
	"github.com/tabibumrs/tabibu-server/modules/persons/privileges"
	"github.com/tabibumrs/tabibu-server/modules/persons/repo"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	messaging *messaging.Manager
	auth      module.AuthDeps
}

var _ Service = (*Module)(nil)

func New(deps module.Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB),
		messaging:  messaging.New(deps.Broker),
		auth:       deps.Auth,
	}
}

// SetRBAC backfills the RBAC checker after construction — persons.New must
// run before admin.New (admin.Deps needs persons.Service() as a constructor
// argument), but deps.Auth.RBAC only exists after admin bootstraps it via
// rbac.New(adminModule), which itself needs adminModule to already exist.
// Mirrors admin.Module's own SetRBAC for the same reason: cmd/server.go
// calls this right after deps.Auth.RBAC is set.
func (m *Module) SetRBAC(rbac module.RBACChecker) { m.auth.RBAC = rbac }

func (m *Module) Name() string { return "persons" }

// Service returns the cross-module read interface. Other modules depend on
// this, never on *Module directly.
func (m *Module) Service() Service { return m.Repository }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.messaging)

	readGroup := v1.Group("/persons", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	readGroup.Get("/", h.List)
	readGroup.Get("/attribute-types", h.ListAttributeTypes)
	readGroup.Get("/attribute-types/:id", h.GetAttributeType)
	readGroup.Get("/relationship-types", h.ListRelationshipTypes)
	readGroup.Get("/relationship-types/:id", h.GetRelationshipType)
	readGroup.Get("/:id", h.Get)
	readGroup.Get("/:id/address", h.ListAddresses)
	readGroup.Get("/:id/attributes", h.ListAttributes)
	readGroup.Get("/:id/relationships", h.ListRelationships)

	writeGroup := v1.Group("/persons", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	writeGroup.Post("/", h.Create)
	writeGroup.Post("/attribute-types", h.CreateAttributeType)
	writeGroup.Put("/attribute-types/:id", h.UpdateAttributeType)
	writeGroup.Delete("/attribute-types/:id", h.RetireAttributeType)
	writeGroup.Post("/relationship-types", h.CreateRelationshipType)
	writeGroup.Put("/relationship-types/:id", h.UpdateRelationshipType)
	writeGroup.Delete("/relationship-types/:id", h.RetireRelationshipType)
	writeGroup.Post("/:id/address", h.CreateAddress)
	writeGroup.Put("/:id/address/:addressId", h.UpdateAddress)
	writeGroup.Post("/:id/next-of-kin", h.CreateNextOfKin)
	writeGroup.Put("/:id/next-of-kin/:relationshipId", h.UpdateNextOfKin)
	writeGroup.Post("/:id/attributes", h.CreateAttribute)
	writeGroup.Put("/:id/attributes/:attributeId", h.UpdateAttribute)
	writeGroup.Put("/:id", h.Update)
	writeGroup.Delete("/:id", h.VoidPerson)
	writeGroup.Delete("/:id/address/:addressId", h.VoidAddress)
	writeGroup.Delete("/:id/attributes/:attributeId", h.VoidAttribute)
}

func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, m.messaging)
	g := v1api.Group("/persons")
	g.Get("/", h.List)
	g.Get("/attribute-types", h.ListAttributeTypes)
	g.Get("/attribute-types/:id", h.GetAttributeType)
	g.Get("/relationship-types", h.ListRelationshipTypes)
	g.Get("/relationship-types/:id", h.GetRelationshipType)
	g.Get("/:id", h.Get)
	g.Get("/:id/address", h.ListAddresses)
	g.Get("/:id/attributes", h.ListAttributes)
	g.Get("/:id/relationships", h.ListRelationships)
	g.Post("/", h.Create)
	g.Post("/attribute-types", h.CreateAttributeType)
	g.Put("/attribute-types/:id", h.UpdateAttributeType)
	g.Delete("/attribute-types/:id", h.RetireAttributeType)
	g.Post("/relationship-types", h.CreateRelationshipType)
	g.Put("/relationship-types/:id", h.UpdateRelationshipType)
	g.Delete("/relationship-types/:id", h.RetireRelationshipType)
	g.Post("/:id/address", h.CreateAddress)
	g.Put("/:id/address/:addressId", h.UpdateAddress)
	g.Post("/:id/next-of-kin", h.CreateNextOfKin)
	g.Put("/:id/next-of-kin/:relationshipId", h.UpdateNextOfKin)
	g.Post("/:id/attributes", h.CreateAttribute)
	g.Put("/:id/attributes/:attributeId", h.UpdateAttribute)
	g.Put("/:id", h.Update)
	g.Delete("/:id", h.VoidPerson)
	g.Delete("/:id/address/:addressId", h.VoidAddress)
	g.Delete("/:id/attributes/:attributeId", h.VoidAttribute)
}
