package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	"gorm.io/gorm"
)

// ErrInstallationNotFound is returned by GetInstallation/UpdateInstallation
// when the installations table has no row yet — cli/db/bootstrap.go's
// ensureInstallation is what's supposed to put one there (see its own doc
// comment), so this generally means bootstrap hasn't run against this DB.
var ErrInstallationNotFound = errors.New("admin: installation not found")

// UpdateInstallationRequest carries a partial update — nil fields are left
// unchanged. Only facility-identity fields are editable here; SchemaVersion/
// AppVersion/InstalledAt/InstalledBy reflect the actual software install and
// are never client-settable.
type UpdateInstallationRequest struct {
	FacilityName *string
	KmhflCode    *string
	County       *string
	SubCounty    *string
	Country      *string
	CurrencyCode *string
}

// GetInstallation backs GET /admin/installation — a client app fetches this
// on startup (auth-only, no privilege check — same rationale as
// GET /admin/departments and GET /enums) alongside enums, since every screen
// that renders a price needs the installation's currency. installations is a
// single-row table by convention (not a DB constraint), so this always
// returns the lowest-id row.
func (r *Repo) GetInstallation(ctx context.Context) (models.Installation, error) {
	var inst models.Installation
	err := r.db.WithContext(ctx).Order("id ASC").First(&inst).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Installation{}, ErrInstallationNotFound
	}
	if err != nil {
		return models.Installation{}, fmt.Errorf("admin: get installation: %w", err)
	}
	return inst, nil
}

func (r *Repo) UpdateInstallation(ctx context.Context, req UpdateInstallationRequest) (models.Installation, error) {
	current, err := r.GetInstallation(ctx)
	if err != nil {
		return models.Installation{}, err
	}

	updates := map[string]any{}
	if req.FacilityName != nil {
		updates["facility_name"] = *req.FacilityName
	}
	if req.KmhflCode != nil {
		updates["kmhfl_code"] = *req.KmhflCode
	}
	if req.County != nil {
		updates["county"] = *req.County
	}
	if req.SubCounty != nil {
		updates["sub_county"] = *req.SubCounty
	}
	if req.Country != nil {
		updates["country"] = *req.Country
	}
	if req.CurrencyCode != nil {
		updates["currency_code"] = *req.CurrencyCode
	}
	if len(updates) == 0 {
		return current, nil
	}

	if err := r.db.WithContext(ctx).Model(&models.Installation{}).
		Where("id = ?", current.ID).
		Updates(updates).Error; err != nil {
		return models.Installation{}, fmt.Errorf("admin: update installation: %w", err)
	}
	return r.GetInstallation(ctx)
}
