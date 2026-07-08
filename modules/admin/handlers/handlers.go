package handlers

import (
	"time"

	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo            repo.Repository
	rbac            module.RBACChecker
	jwtSecret       string
	tokenTTL        time.Duration
	superAdminEmail string
	devMode         bool
}

func New(r repo.Repository, rbac module.RBACChecker, jwtSecret string, tokenTTL time.Duration, superAdminEmail string, devMode bool) *Handler {
	return &Handler{repo: r, rbac: rbac, jwtSecret: jwtSecret, tokenTTL: tokenTTL, superAdminEmail: superAdminEmail, devMode: devMode}
}
