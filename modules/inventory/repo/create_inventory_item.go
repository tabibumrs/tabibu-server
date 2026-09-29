package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"gorm.io/gorm"
)

// CreateInventoryItem always starts current_quantity at 0, regardless of
// req.InitialQuantity — if InitialQuantity > 0, a real batch + a "receipt"
// movement row are inserted in the same transaction and current_quantity is
// updated to match, exactly the same three-writes-per-quantity-change shape
// every later restock uses (see CreateBatch). There is no code path
// anywhere that changes current_quantity without a corresponding movement
// row — the audit trail is complete from an item's very first unit.
//
// This runs synchronously (not through the async decrement pipeline) —
// receiving/creating stock is a single deliberate staff action, not a
// concurrent multi-instance race the way order-driven dispensing can be.
func (r *Repo) CreateInventoryItem(ctx context.Context, claims auth.Claims, req models.CreateInventoryItemRequest) (models.InventoryItem, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.InventoryItem{}).Where("item_code = ?", req.ItemCode).Count(&count).Error; err != nil {
		return models.InventoryItem{}, fmt.Errorf("inventory: create inventory item: %w", err)
	}
	if count > 0 {
		return models.InventoryItem{}, fmt.Errorf("inventory: create inventory item: %w", ErrDuplicateItemCode)
	}

	item := models.InventoryItem{
		ID:              uuid.NewString(),
		DepartmentID:    req.DepartmentID,
		ConceptID:       req.ConceptID,
		DrugID:          req.DrugID,
		ItemName:        req.ItemName,
		ItemCode:        req.ItemCode,
		UnitOfMeasure:   req.UnitOfMeasure,
		CurrentQuantity: 0,
		ReorderLevel:    &req.ReorderLevel,
		Category:        req.Category,
		IsActive:        true,
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
		if req.InitialQuantity <= 0 {
			return nil
		}
		batchNumber := "INITIAL"
		if req.InitialBatchNumber != nil && *req.InitialBatchNumber != "" {
			batchNumber = *req.InitialBatchNumber
		}
		batch := models.InventoryBatch{
			ID:              uuid.NewString(),
			InventoryItemID: item.ID,
			BatchNumber:     batchNumber,
			ExpiryDate:      req.InitialExpiryDate,
			Quantity:        req.InitialQuantity,
		}
		if err := tx.Create(&batch).Error; err != nil {
			return err
		}
		movement := models.InventoryMovement{
			ID:              uuid.NewString(),
			InventoryItemID: item.ID,
			BatchID:         &batch.ID,
			DepartmentID:    &req.DepartmentID,
			MovementType:    "receipt",
			Quantity:        req.InitialQuantity,
			PerformedBy:     &claims.UserID,
		}
		if err := tx.Create(&movement).Error; err != nil {
			return err
		}
		item.CurrentQuantity = req.InitialQuantity
		return tx.Model(&models.InventoryItem{}).Where("id = ?", item.ID).
			Update("current_quantity", req.InitialQuantity).Error
	})
	if err != nil {
		return models.InventoryItem{}, fmt.Errorf("inventory: create inventory item: %w", err)
	}
	return item, nil
}
