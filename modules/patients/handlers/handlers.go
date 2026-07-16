package handlers

import (
	module "github.com/tabibumrs/tabibu-server/modules"
	"github.com/tabibumrs/tabibu-server/modules/patients/messaging"
	"github.com/tabibumrs/tabibu-server/modules/patients/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo      repo.Repository
	messaging *messaging.Manager
	rbac      module.RBACChecker
}

func New(r repo.Repository, msg *messaging.Manager, rbac module.RBACChecker) *Handler {
	return &Handler{repo: r, messaging: msg, rbac: rbac}
}
