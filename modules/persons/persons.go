package persons

import (
	"github.com/BryanMwangi/pine"
	"github.com/Nexus-Labs-254/Tabibu-Server/middlewares"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/handlers"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/privileges"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/repo"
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

func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository)

	readGroup := v1.Group("/persons", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Read))
	readGroup.Get("/", h.List)
	readGroup.Get("/:id", h.Get)

	writeGroup := v1.Group("/persons", m.auth.Middleware, middlewares.RequirePrivilege(m.auth.RBAC, privileges.Write))
	writeGroup.Post("/", h.Create)
}

func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository)
	g := v1api.Group("/persons")
	g.Get("/", h.List)
	g.Get("/:id", h.Get)
	g.Post("/", h.Create)
}
