package handlers

import (
	"strings"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/tomlconfig"
)

type gatewayConfigResponse struct {
	BaseURL         string `json:"base_url"`
	HospitalID      string `json:"hospital_id"`
	APIKeySet       bool   `json:"api_key_set"`
	RestartRequired bool   `json:"restart_required,omitempty"`
	Note            string `json:"note,omitempty"`
}

// GetGatewayConfig returns the live in-memory base_url/hospital_id, plus
// whether an api_key is configured — never the key itself.
func (h *Handler) GetGatewayConfig(c *pine.Ctx) error {
	return c.JSON(gatewayConfigResponse{
		BaseURL:    h.baseURL,
		HospitalID: h.hospitalID,
		APIKeySet:  h.apiKeySet,
	})
}

type updateGatewayConfigRequest struct {
	BaseURL    string `json:"base_url"`
	HospitalID string `json:"hospital_id"`
	APIKey     string `json:"api_key,omitempty"`
}

// UpdateGatewayConfig rewrites the [concepts] section of the running
// server's own tabibu.toml. It does not take effect on the live process —
// Tabibu has no config hot-reload path — a `tabibu server restart` (works
// locally and remotely) is required to apply the change.
func (h *Handler) UpdateGatewayConfig(c *pine.Ctx) error {
	req := new(updateGatewayConfigRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}
	if req.BaseURL == "" || req.HospitalID == "" {
		return h.Error(c, apierr.CodeConceptGatewayFieldsRequired)
	}
	if !strings.HasPrefix(req.BaseURL, "http://") && !strings.HasPrefix(req.BaseURL, "https://") {
		return h.Error(c, apierr.CodeInvalidConceptGatewayURL)
	}

	kv := map[string]string{
		"base_url":    req.BaseURL,
		"hospital_id": req.HospitalID,
	}
	apiKeySet := h.apiKeySet
	if req.APIKey != "" {
		kv["api_key"] = req.APIKey
		apiKeySet = true
	}
	if err := tomlconfig.SetKeys(h.tomlPath, "concepts", kv); err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}

	return c.JSON(gatewayConfigResponse{
		BaseURL:         req.BaseURL,
		HospitalID:      req.HospitalID,
		APIKeySet:       apiKeySet,
		RestartRequired: true,
		Note:            "run `tabibu server restart` to apply this change",
	})
}
