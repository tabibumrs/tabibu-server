package handlers

import (
	"github.com/tabibumrs/tabibu-server/modules/orders/messaging"
	"github.com/tabibumrs/tabibu-server/modules/orders/repo"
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
