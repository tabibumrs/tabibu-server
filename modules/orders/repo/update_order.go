package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/orders/models"
)

// UpdateOrder carries a partial update — nil fields are left unchanged.
func (r *Repo) UpdateOrder(ctx context.Context, id int64, req models.UpdateOrderRequest) (models.Order, error) {
	updates := map[string]interface{}{}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Instructions != nil {
		updates["instructions"] = *req.Instructions
	}
	if req.DateFulfilled != nil {
		updates["date_fulfilled"] = *req.DateFulfilled
	}
	if len(updates) > 0 {
		result := r.db.WithContext(ctx).Model(&models.Order{}).
			Where("id = ? AND voided = false", id).
			Updates(updates)
		if result.Error != nil {
			return models.Order{}, fmt.Errorf("orders: update order: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return models.Order{}, fmt.Errorf("orders: update order: %w", ErrOrderNotFound)
		}
	}
	return r.GetOrder(ctx, id)
}
