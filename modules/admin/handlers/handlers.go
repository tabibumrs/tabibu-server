package handlers

import (
	"time"

	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo            repo.Repository
	rbac            module.RBACChecker
	jwtSecret       string
	tokenTTL        time.Duration
	superAdminEmail string
	devMode         bool
	logLocation     string
}

func New(r repo.Repository, rbac module.RBACChecker, jwtSecret string, tokenTTL time.Duration, superAdminEmail string, devMode bool, logLocation string) *Handler {
	return &Handler{repo: r, rbac: rbac, jwtSecret: jwtSecret, tokenTTL: tokenTTL, superAdminEmail: superAdminEmail, devMode: devMode, logLocation: logLocation}
}
