package handlers

import (
	"sync"

	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/apierr"
	pkgextension "github.com/Nexus-Labs-254/Tabibu-Server/pkg/extension"
)

type Handler struct {
	apierr.Responder
	repo          repo.Repository
	rbac          module.RBACChecker
	runtime       pkgextension.ExtensionRuntime
	jwtSecret     string // AUTH_JWT_SECRET — signs extension→Tabibu tokens (POST /token)
	extViewSecret string // ephemeral ext secret — signs WebView tokens (GET /token)
	devMode       bool
	proxies       sync.Map
}

func New(r repo.Repository, rbac module.RBACChecker, runtime pkgextension.ExtensionRuntime, jwtSecret, extViewSecret string, devMode bool) *Handler {
	return &Handler{
		repo:          r,
		rbac:          rbac,
		runtime:       runtime,
		jwtSecret:     jwtSecret,
		extViewSecret: extViewSecret,
		devMode:       devMode,
	}
}
