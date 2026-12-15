// Package dashboard serves the home screen's figures — read-only aggregates
// over other modules' tables, each section gated by the privilege its data
// already needs elsewhere. It owns no tables.
package dashboard

import (
	"github.com/BryanMwangi/pine"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/dashboard/handlers"
	"github.com/tabibumrs/tabibu-server/modules/dashboard/repo"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
	auth module.AuthDeps
}

var _ Service = (*Module)(nil)

func New(deps module.Deps) *Module {
	return &Module{Repository: repo.New(deps.DB), auth: deps.Auth}
}

func (m *Module) Name() string { return "dashboard" }

func (m *Module) Service() Service { return m.Repository }

// RegisterRoutes — any signed-in user; the handler decides which sections
// the caller's role gets.
func (m *Module) RegisterRoutes(v1 *pine.Group) {
	h := handlers.New(m.Repository, m.auth.RBAC)
	v1.Group("/dashboard", m.auth.Middleware).Get("/", h.GetDashboard)
}

// RegisterAPIRoutes implements module.APIModule — every section (the API key
// is the authorization boundary).
func (m *Module) RegisterAPIRoutes(v1api *pine.Group) {
	h := handlers.New(m.Repository, nil)
	v1api.Group("/dashboard").Get("/", h.GetDashboard)
}
