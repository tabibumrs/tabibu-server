package handlers

import (
	module "github.com/Nexus-Labs-254/Tabibu-Server/modules"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/messaging"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/repo"
)

type Handler struct {
	repo      repo.Repository
	messaging *messaging.Manager
	rbac      module.RBACChecker
}

func New(r repo.Repository, msg *messaging.Manager, rbac module.RBACChecker) *Handler {
	return &Handler{repo: r, messaging: msg, rbac: rbac}
}
