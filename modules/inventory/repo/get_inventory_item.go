package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
)

// GetInventoryItem eager-loads batches and recent movements — the detail
// screen displays everything at once, per the stakes involved (a hospital's
// stock ledger, not a place to summarize away detail).
func (r *Repo) GetInventoryItem(ctx context.Context, id string) (models.InventoryItemWithStock, error) {
	var item models.InventoryItem
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&item).Error; err != nil {
		return models.InventoryItemWithStock{}, fmt.Errorf("inventory: get inventory item: %w", ErrInventoryItemNotFound)
	}

	var batches []models.InventoryBatch
	if err := r.db.WithContext(ctx).Where("inventory_item_id = ?", id).
		Order("expiry_date ASC NULLS LAST").Find(&batches).Error; err != nil {
		return models.InventoryItemWithStock{}, fmt.Errorf("inventory: get inventory item: %w", err)
	}

	var movements []models.InventoryMovement
	if err := r.db.WithContext(ctx).Where("inventory_item_id = ?", id).
		Order("created_at DESC").Limit(50).Find(&movements).Error; err != nil {
		return models.InventoryItemWithStock{}, fmt.Errorf("inventory: get inventory item: %w", err)
	}

	return models.InventoryItemWithStock{InventoryItem: item, Batches: batches, RecentMovements: movements}, nil
}
