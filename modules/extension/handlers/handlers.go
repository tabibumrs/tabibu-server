package handlers

import (
	"sync"

	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/repo"
	pkgextension "github.com/Nexus-Labs-254/Tabibu-Server/pkg/extension"
)

type Handler struct {
	repo      repo.Repository
	rbac      module.RBACChecker
	runtime   pkgextension.ExtensionRuntime
	jwtSecret string
	devMode   bool
	proxies   sync.Map
}

func New(r repo.Repository, rbac module.RBACChecker, runtime pkgextension.ExtensionRuntime, jwtSecret string, devMode bool) *Handler {
	return &Handler{
		repo:      r,
		rbac:      rbac,
		runtime:   runtime,
		jwtSecret: jwtSecret,
		devMode:   devMode,
	}
}
