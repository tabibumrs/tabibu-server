package handlers

import (
	"github.com/tabibumrs/tabibu-server/modules/concepts/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
)

type Handler struct {
	apierr.Responder
	repo       repo.Repository
	baseURL    string
	hospitalID string
	tomlPath   string
}

func New(r repo.Repository, baseURL, hospitalID, tomlPath string) *Handler {
	return &Handler{repo: r, baseURL: baseURL, hospitalID: hospitalID, tomlPath: tomlPath}
}
