package handlers

import (
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/repo"
)

type Handler struct {
	repo            repo.Repository
	jwtSecret       string
	tokenTTL        time.Duration
	superAdminEmail string
}

func New(r repo.Repository, jwtSecret string, tokenTTL time.Duration, superAdminEmail string) *Handler {
	return &Handler{repo: r, jwtSecret: jwtSecret, tokenTTL: tokenTTL, superAdminEmail: superAdminEmail}
}
