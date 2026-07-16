package persons

import (
	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/middlewares"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/persons/handlers"
	"github.com/tabibumrs/tabibu-server/modules/persons/privileges"
	"github.com/tabibumrs/tabibu-server/modules/persons/repo"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	auth module.AuthDeps
}

var _ Service = (*Module)(nil)

func New(deps module.Deps) *Module {
	return &Module{
		Repository: repo.New(deps.DB),
		auth:       deps.Auth,
	}
}

func (m *Module) Name() string { return "persons" }

// Service returns the cross-module read interface. Other modules depend on
// this, never on *Module directly.
func (m *Module) Service() Service { return m.Repository }

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository)

	readGroup := v1.Group("/persons", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	readGroup.Get("/", h.List)
	readGroup.Get("/:id", h.Get)
	readGroup.Get("/:id/address", h.ListAddresses)
	readGroup.Get("/:id/attributes", h.ListAttributes)

	writeGroup := v1.Group("/persons", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	writeGroup.Post("/", h.Create)
	writeGroup.Post("/:id/address", h.CreateAddress)
	writeGroup.Post("/:id/next-of-kin", h.CreateNextOfKin)
	writeGroup.Post("/:id/attributes", h.CreateAttribute)
	writeGroup.Delete("/:id", h.VoidPerson)
	writeGroup.Delete("/:id/address/:addressId", h.VoidAddress)
	writeGroup.Delete("/:id/attributes/:attributeId", h.VoidAttribute)
}

func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository)
	g := v1api.Group("/persons")
	g.Get("/", h.List)
	g.Get("/:id", h.Get)
	g.Get("/:id/address", h.ListAddresses)
	g.Get("/:id/attributes", h.ListAttributes)
	g.Post("/", h.Create)
	g.Post("/:id/address", h.CreateAddress)
	g.Post("/:id/next-of-kin", h.CreateNextOfKin)
	g.Post("/:id/attributes", h.CreateAttribute)
	g.Delete("/:id", h.VoidPerson)
	g.Delete("/:id/address/:addressId", h.VoidAddress)
	g.Delete("/:id/attributes/:attributeId", h.VoidAttribute)
}
