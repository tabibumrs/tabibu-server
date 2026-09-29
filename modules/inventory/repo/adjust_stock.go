package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"gorm.io/gorm"
)

// AdjustStock is a manual correction (breakage, expiry write-off, physical
// count reconciliation) — req.Reason is always stored on the movement row;
// the caller-facing request type makes it required. A negative Delta still
// respects the floor-of-zero guard, same as a dispense.
func (r *Repo) AdjustStock(ctx context.Context, claims auth.Claims, req models.AdjustStockRequest) error {
	var item models.InventoryItem
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", req.InventoryItemID).First(&item).Error; err != nil {
		return fmt.Errorf("inventory: adjust stock: %w", ErrInventoryItemNotFound)
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		movement := models.InventoryMovement{
			ID:              uuid.NewString(),
			InventoryItemID: req.InventoryItemID,
			BatchID:         req.BatchID,
			DepartmentID:    &item.DepartmentID,
			MovementType:    "adjustment",
			Quantity:        req.Delta,
			PerformedBy:     &claims.UserID,
			Notes:           &req.Reason,
		}
		if err := tx.Create(&movement).Error; err != nil {
			return err
		}
		result := tx.Model(&models.InventoryItem{}).
			Where("id = ? AND current_quantity + ? >= 0", req.InventoryItemID, req.Delta).
			Update("current_quantity", gorm.Expr("current_quantity + ?", req.Delta))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrInsufficientStock
		}
		if req.BatchID != nil {
			result := tx.Model(&models.InventoryBatch{}).
				Where("id = ? AND quantity + ? >= 0", *req.BatchID, req.Delta).
				Update("quantity", gorm.Expr("quantity + ?", req.Delta))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return ErrInsufficientStock
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("inventory: adjust stock: %w", err)
	}
	return nil
}
