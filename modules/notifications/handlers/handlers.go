package handlers

import "github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/repo"

type Handler struct {
	repo repo.Repository
}

func New(r repo.Repository) *Handler {
	return &Handler{repo: r}
}
