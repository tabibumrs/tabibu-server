package handlers

import (
	"errors"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/admin/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// GetInstallation handles GET /admin/installation — auth-only, no privilege
// check (see admin.go's routing comment), since every client app fetches
// this on startup alongside /enums to render prices in the installation's
// own currency.
func (h *Handler) GetInstallation(c *pine.Ctx) error {
	inst, err := h.repo.GetInstallation(c.Context())
	if err != nil {
		if errors.Is(err, repo.ErrInstallationNotFound) {
			return h.Error(c, apierr.CodeInstallationNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(inst))
}

type updateInstallationRequest struct {
	FacilityName *string `json:"facility_name"`
	KmhflCode    *string `json:"kmhfl_code"`
	County       *string `json:"county"`
	SubCounty    *string `json:"sub_county"`
	Country      *string `json:"country"`
	CurrencyCode *string `json:"currency_code"`
}

// UpdateInstallation handles PUT /admin/installation — gated behind
// admin:installation:manage (JWT path) / the API key itself (CLI path, see
// RegisterAPIRoutes' own doc comment).
func (h *Handler) UpdateInstallation(c *pine.Ctx) error {
	req := new(updateInstallationRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	inst, err := h.repo.UpdateInstallation(c.Context(), repo.UpdateInstallationRequest{
		FacilityName: req.FacilityName,
		KmhflCode:    req.KmhflCode,
		County:       req.County,
		SubCounty:    req.SubCounty,
		Country:      req.Country,
		CurrencyCode: req.CurrencyCode,
	})
	if err != nil {
		if errors.Is(err, repo.ErrInstallationNotFound) {
			return h.Error(c, apierr.CodeInstallationNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(inst)
}
