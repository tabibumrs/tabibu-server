package handlers

import (
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/messaging"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/patients/repo"
)

type Handler struct {
	repo      repo.Repository
	messaging *messaging.Manager
}

func New(r repo.Repository, msg *messaging.Manager) *Handler {
	return &Handler{repo: r, messaging: msg}
}
