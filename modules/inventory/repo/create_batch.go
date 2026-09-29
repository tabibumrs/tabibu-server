package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"gorm.io/gorm"
)

// CreateBatch receives new stock into an existing item (e.g. a fresh
// shipment) — always a real batch + a "receipt" movement row, never a bare
// current_quantity write. Synchronous, same reasoning as
// CreateInventoryItem's own initial-stock path.
func (r *Repo) CreateBatch(ctx context.Context, claims auth.Claims, req models.CreateBatchRequest) (models.InventoryBatch, error) {
	var item models.InventoryItem
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", req.InventoryItemID).First(&item).Error; err != nil {
		return models.InventoryBatch{}, fmt.Errorf("inventory: create batch: %w", ErrInventoryItemNotFound)
	}

	batch := models.InventoryBatch{
		ID:              uuid.NewString(),
		InventoryItemID: req.InventoryItemID,
		BatchNumber:     req.BatchNumber,
		ExpiryDate:      req.ExpiryDate,
		Quantity:        req.Quantity,
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&batch).Error; err != nil {
			return err
		}
		movement := models.InventoryMovement{
			ID:              uuid.NewString(),
			InventoryItemID: req.InventoryItemID,
			BatchID:         &batch.ID,
			DepartmentID:    &item.DepartmentID,
			MovementType:    "receipt",
			Quantity:        req.Quantity,
			PerformedBy:     &claims.UserID,
		}
		if err := tx.Create(&movement).Error; err != nil {
			return err
		}
		return tx.Model(&models.InventoryItem{}).Where("id = ?", req.InventoryItemID).
			Update("current_quantity", gorm.Expr("current_quantity + ?", req.Quantity)).Error
	})
	if err != nil {
		return models.InventoryBatch{}, fmt.Errorf("inventory: create batch: %w", err)
	}
	return batch, nil
}
