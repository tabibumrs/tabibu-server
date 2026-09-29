package handlers

import (
	"github.com/tabibumrs/tabibu-server/modules/inventory/messaging"
	"github.com/tabibumrs/tabibu-server/modules/inventory/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo      repo.Repository
	messaging *messaging.Manager
}

func New(r repo.Repository, msg *messaging.Manager) *Handler {
	return &Handler{repo: r, messaging: msg}
}
