package handlers

import (
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo repo.Repository
}

func New(r repo.Repository) *Handler {
	return &Handler{repo: r}
}
