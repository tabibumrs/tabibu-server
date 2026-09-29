package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/billing/models"
)

// GetBill eager-loads bill items — as static as an order once generated.
// Deliberately excludes transactions/payment_events: bills.paid_amount/
// status already tell the settled-or-not story cheaply, and on-demand event
// fetching for the detail view is a documented future deferral, not built
// this phase.
func (r *Repo) GetBill(ctx context.Context, id int64) (models.BillWithItems, error) {
	var bill models.Bill
	if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&bill).Error; err != nil {
		return models.BillWithItems{}, fmt.Errorf("billing: get bill: %w", ErrBillNotFound)
	}
	var items []models.BillItem
	if err := r.db.WithContext(ctx).Where("bill_id = ? AND voided = false", id).Find(&items).Error; err != nil {
		return models.BillWithItems{}, fmt.Errorf("billing: get bill: %w", err)
	}
	return models.BillWithItems{Bill: bill, Items: items}, nil
}
