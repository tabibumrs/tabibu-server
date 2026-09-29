package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"gorm.io/gorm"
)

// ApplyDispenseDecrement is called by the async consumer (see
// modules/inventory/messaging). The conditional UPDATE ... WHERE
// processed_at IS NULL on the dispense's own row is the atomic idempotency
// claim — only one execution, across any number of app instances or
// at-least-once redeliveries, ever sees RowsAffected == 1, and it runs in
// the same transaction as the stock decrement, so a rollback of one rolls
// back the other. No separate claims table — the dispense row already is
// the intent record.
func (r *Repo) ApplyDispenseDecrement(ctx context.Context, dispenseID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.InventoryDispense{}).
			Where("id = ? AND processed_at IS NULL", dispenseID).
			Update("processed_at", time.Now())
		if result.Error != nil {
			return fmt.Errorf("inventory: apply dispense decrement: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return nil // already processed — a redelivery — no-op
		}

		var dispense models.InventoryDispense
		if err := tx.First(&dispense, "id = ?", dispenseID).Error; err != nil {
			return fmt.Errorf("inventory: apply dispense decrement: %w", err)
		}

		movement := models.InventoryMovement{
			ID:              dispense.ID, // reuses the dispense's own id — one movement per dispense, no separate uuid needed
			InventoryItemID: dispense.InventoryItemID,
			BatchID:         dispense.BatchID,
			DepartmentID:    &dispense.DepartmentID,
			MovementType:    "dispense",
			Quantity:        -dispense.Quantity,
			PerformedBy:     dispense.DispensedBy,
			Notes:           dispense.Notes,
		}
		if err := tx.Create(&movement).Error; err != nil {
			return fmt.Errorf("inventory: apply dispense decrement: %w", err)
		}

		result = tx.Model(&models.InventoryItem{}).
			Where("id = ? AND current_quantity >= ?", dispense.InventoryItemID, dispense.Quantity).
			Update("current_quantity", gorm.Expr("current_quantity - ?", dispense.Quantity))
		if result.Error != nil {
			return fmt.Errorf("inventory: apply dispense decrement: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrInsufficientStock
		}

		if dispense.BatchID != nil {
			result = tx.Model(&models.InventoryBatch{}).
				Where("id = ? AND quantity >= ?", *dispense.BatchID, dispense.Quantity).
				Update("quantity", gorm.Expr("quantity - ?", dispense.Quantity))
			if result.Error != nil {
				return fmt.Errorf("inventory: apply dispense decrement: %w", result.Error)
			}
			if result.RowsAffected == 0 {
				return ErrInsufficientStock
			}
		}
		return nil
	})
}
