package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
)

// CreateDispense validates the referenced order (when set) with a direct
// existence check against the orders table — not orders.Service, which
// inventory no longer depends on (orders depends on inventory.Service now,
// not the reverse; see design notes) — then inserts the inventory_dispenses
// row and returns immediately. It does not touch inventory_items.current_quantity
// or write an inventory_movements row. The stock effect is applied
// asynchronously by ApplyDispenseDecrement, triggered by the handler
// publishing TopicDispenseRecorded after this call returns (see design note
// on async decrement: some inventory items — service/equipment resources —
// aren't meant to be decremented at all; keeping this step separate from
// recording the dispense itself is what makes that distinction possible
// later without touching this method).
func (r *Repo) CreateDispense(ctx context.Context, claims auth.Claims, req models.CreateDispenseRequest) (models.InventoryDispense, error) {
	if req.OrderID != nil {
		var exists int64
		if err := r.db.WithContext(ctx).Table("orders").Where("id = ?", *req.OrderID).Limit(1).Count(&exists).Error; err != nil {
			return models.InventoryDispense{}, fmt.Errorf("inventory: create dispense: %w", err)
		}
		if exists == 0 {
			return models.InventoryDispense{}, fmt.Errorf("inventory: create dispense: %w", ErrOrderNotFound)
		}
	}

	dispensedBy := claims.UserID
	dispense := models.InventoryDispense{
		ID:              uuid.NewString(),
		InventoryItemID: req.InventoryItemID,
		BatchID:         req.BatchID,
		DepartmentID:    req.DepartmentID,
		PatientID:       req.PatientID,
		OrderID:         req.OrderID,
		DrugOrderID:     req.DrugOrderID,
		Quantity:        req.Quantity,
		DispensedBy:     &dispensedBy,
		Notes:           req.Notes,
	}
	if err := r.db.WithContext(ctx).Create(&dispense).Error; err != nil {
		return models.InventoryDispense{}, fmt.Errorf("inventory: create dispense: %w", err)
	}
	return dispense, nil
}
