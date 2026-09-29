package repo

import (
	"context"
	"fmt"
	"time"
)

// VoidOrder soft-deletes an order row. RowsAffected == 0 means the row
// either doesn't exist or was already voided — both surface as
// ErrOrderNotFound rather than a generic success, since a second void on an
// already-voided row should 404, not silently succeed.
func (r *Repo) VoidOrder(ctx context.Context, id int64, voidedBy, reason string) error {
	result := r.db.WithContext(ctx).Table("orders").
		Where("id = ? AND voided = false", id).
		Updates(map[string]interface{}{
			"voided": true, "voided_by": voidedBy, "date_voided": time.Now(), "void_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("orders: void order: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrOrderNotFound
	}
	return nil
}
