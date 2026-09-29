package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/billing/models"
)

// ListProviders returns every seeded payment_providers row — including
// inactive ones, so the frontend can show a disabled "coming soon" option
// rather than omitting a provider entirely (see the record-payment form's
// own doc note).
func (r *Repo) ListProviders(ctx context.Context) ([]models.PaymentProvider, error) {
	var providers []models.PaymentProvider
	if err := r.db.WithContext(ctx).Order("provider_name ASC").Find(&providers).Error; err != nil {
		return nil, fmt.Errorf("billing: list providers: %w", err)
	}
	return providers, nil
}
