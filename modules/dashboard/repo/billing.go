package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
	"gorm.io/gorm"
)

func (r *Repo) BillingSection(ctx context.Context, rg models.Range) (models.BillingSection, error) {
	var out models.BillingSection
	bills := func() *gorm.DB { return r.db.Table("bills").Where("voided = false") }

	billed, prevBilled, err := r.perDay(ctx, rg, bills, "created_at", "SUM(total_amount)")
	if err != nil {
		return out, fmt.Errorf("dashboard: billing: billed: %w", err)
	}
	collected, prevCollected, err := r.perDay(ctx, rg, bills, "created_at", "SUM(paid_amount)")
	if err != nil {
		return out, fmt.Errorf("dashboard: billing: collected: %w", err)
	}
	var unpaid float64
	err = bills().WithContext(ctx).Where("status IN ('open','partial')").
		Select("COALESCE(SUM(total_amount - paid_amount - waived_amount), 0)").Scan(&unpaid).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: billing: unpaid: %w", err)
	}
	out.Billed = models.Metric{Value: sum(billed), Change: change(sum(billed), prevBilled), Series: billed}
	out.Collected = models.Metric{Value: sum(collected), Change: change(sum(collected), prevCollected), Series: collected}
	out.Unpaid = models.Metric{Value: unpaid, Series: billed}
	return out, nil
}
