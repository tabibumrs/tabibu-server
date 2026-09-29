package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/billing/models"
	"gorm.io/gorm"
)

// GetBillingSummary backs the billing screen's per-status summary cards.
// Open/Partial/Waived sum total_amount for bills in that status; Paid sums
// paid_amount (the amount actually collected, not the invoiced total);
// Cancelled is a count, not a dollar figure — a cancelled bill carries no
// meaningful amount to highlight.
func (r *Repo) GetBillingSummary(ctx context.Context) (models.BillingSummary, error) {
	var summary models.BillingSummary
	base := r.db.WithContext(ctx).Model(&models.Bill{}).Where("voided = false")

	sumFor := func(status string) (float64, error) {
		var total float64
		err := base.Session(&gorm.Session{}).Where("status = ?", status).
			Select("COALESCE(SUM(total_amount), 0)").Row().Scan(&total)
		return total, err
	}

	var err error
	if summary.Open, err = sumFor("open"); err != nil {
		return models.BillingSummary{}, fmt.Errorf("billing: get billing summary: %w", err)
	}
	if summary.Partial, err = sumFor("partial"); err != nil {
		return models.BillingSummary{}, fmt.Errorf("billing: get billing summary: %w", err)
	}
	if summary.Waived, err = sumFor("waived"); err != nil {
		return models.BillingSummary{}, fmt.Errorf("billing: get billing summary: %w", err)
	}

	var paid float64
	if err := base.Session(&gorm.Session{}).Where("status = ?", "paid").
		Select("COALESCE(SUM(paid_amount), 0)").Row().Scan(&paid); err != nil {
		return models.BillingSummary{}, fmt.Errorf("billing: get billing summary: %w", err)
	}
	summary.Paid = paid

	var cancelled int64
	if err := base.Session(&gorm.Session{}).Where("status = ?", "cancelled").Count(&cancelled).Error; err != nil {
		return models.BillingSummary{}, fmt.Errorf("billing: get billing summary: %w", err)
	}
	summary.Cancelled = cancelled

	return summary, nil
}
