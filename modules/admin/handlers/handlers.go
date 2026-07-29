package handlers

import (
	"time"

	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/admin/messaging"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo            repo.Repository
	rbac            module.RBACChecker
	messaging       *messaging.Manager
	jwtSecret       string
	tokenTTL        time.Duration
	superAdminEmail string
	logLocation     string
}

func New(r repo.Repository, rbac module.RBACChecker, msg *messaging.Manager, jwtSecret string, tokenTTL time.Duration, superAdminEmail string, logLocation string) *Handler {
	return &Handler{repo: r, rbac: rbac, messaging: msg, jwtSecret: jwtSecret, tokenTTL: tokenTTL, superAdminEmail: superAdminEmail, logLocation: logLocation}
}
