package handlers

import (
	"sync"

	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/extensions/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	pkgextension "github.com/tabibumrs/tabibu-server/pkg/extension"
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
