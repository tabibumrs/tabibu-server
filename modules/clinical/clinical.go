package clinical

import (
	"github.com/BryanMwangi/pine"
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/clinical/repo"
	_ "github.com/Nexus-Labs-254/Tabibu-Server/modules/clinical/privileges"
)

type Service = repo.Repository

type Module struct {
	repo.Repository
}

var _ Service = (*Module)(nil)

func New(deps module.Deps) *Module {
	return &Module{Repository: repo.New(deps.DB)}
}

func (m *Module) Name() string { return "clinical" }

func (m *Module) RegisterRoutes(v1 *pine.Group) {}
