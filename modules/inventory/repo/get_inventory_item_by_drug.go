package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"gorm.io/gorm"
)

// GetInventoryItemByDrugID backs orders.CreateOrder's informational stock
// lookup for a drug order — ok is false (not an error) when no inventory
// item has been linked to this drug yet, which is a normal state, not a
// failure.
func (r *Repo) GetInventoryItemByDrugID(ctx context.Context, drugID string) (models.InventoryItem, bool, error) {
	var item models.InventoryItem
	err := r.db.WithContext(ctx).Where("drug_id = ? AND retired = false", drugID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.InventoryItem{}, false, nil
	}
	if err != nil {
		return models.InventoryItem{}, false, fmt.Errorf("inventory: get inventory item by drug: %w", err)
	}
	return item, true, nil
}
