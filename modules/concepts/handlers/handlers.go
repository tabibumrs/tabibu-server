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
	// apiKeySet reflects whether config.ConceptsConfig.APIKey was non-empty
	// at boot — the raw key itself is never held here or returned by any
	// handler response, only this presence flag (see GetGatewayConfig).
	apiKeySet bool
	tomlPath  string
}

func New(r repo.Repository, baseURL, hospitalID string, apiKeySet bool, tomlPath string) *Handler {
	return &Handler{repo: r, baseURL: baseURL, hospitalID: hospitalID, apiKeySet: apiKeySet, tomlPath: tomlPath}
}
