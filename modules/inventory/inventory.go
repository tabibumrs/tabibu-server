package inventory

import (
	"github.com/BryanMwangi/pine"
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/inventory/repo"
	_ "github.com/tabibumrs/tabibu-server/modules/inventory/privileges"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
}

var _ Service = (*Module)(nil)

func New(deps module.Deps) *Module {
	return &Module{Repository: repo.New(deps.DB)}
}

func (m *Module) Name() string { return "inventory" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {}
