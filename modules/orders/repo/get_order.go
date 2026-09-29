package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/orders/models"
	"gorm.io/gorm"
)

// GetOrder fetches an order in full, including its DrugOrder when present —
// orders are static once created (their price, instructions, and drug
// detail never change), so callers fetch everything up front rather than
// lazily.
func (r *Repo) GetOrder(ctx context.Context, id int64) (models.Order, error) {
	var order models.Order
	if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&order).Error; err != nil {
		return models.Order{}, fmt.Errorf("orders: get order: %w", ErrOrderNotFound)
	}
	drugOrder, ok, err := r.getDrugOrder(ctx, order.ID)
	if err != nil {
		return models.Order{}, err
	}
	if ok {
		order.DrugOrder = &drugOrder
	}
	return order, nil
}

// getDrugOrder returns the drug_orders row sharing order.ID, or
// (models.DrugOrder{}, false, nil) when the order isn't a drug order — the
// minority case, so this is a manual second lookup rather than a GORM
// preload.
func (r *Repo) getDrugOrder(ctx context.Context, orderID int64) (models.DrugOrder, bool, error) {
	var drugOrder models.DrugOrder
	err := r.db.WithContext(ctx).First(&drugOrder, "id = ?", orderID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.DrugOrder{}, false, nil
	}
	if err != nil {
		return models.DrugOrder{}, false, fmt.Errorf("orders: get drug order: %w", err)
	}
	return drugOrder, true, nil
}
