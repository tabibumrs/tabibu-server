package handlers

import (
	"github.com/tabibumrs/tabibu-server/modules/notifications/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo repo.Repository
}

func New(r repo.Repository) *Handler {
	return &Handler{repo: r}
}
