package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
)

// CreateOrderable catalogs an orderable — a priced, orderable service/item.
// InventoryItemID, when set, links it to the equipment/supply/drug resource
// behind it (e.g. an "MRI scan" orderable linked to the "MRI machine"
// equipment item) — any category, checked only for existence. This is a
// catalog link only: no reservation/availability-toggle logic.
func (r *Repo) CreateOrderable(ctx context.Context, claims auth.Claims, req models.CreateOrderableRequest) (models.Orderable, error) {
	if req.InventoryItemID != nil {
		var count int64
		if err := r.db.WithContext(ctx).Model(&models.InventoryItem{}).
			Where("id = ? AND retired = false", *req.InventoryItemID).Count(&count).Error; err != nil {
			return models.Orderable{}, fmt.Errorf("inventory: create orderable: %w", err)
		}
		if count == 0 {
			return models.Orderable{}, fmt.Errorf("inventory: create orderable: %w", ErrInventoryItemNotFound)
		}
	}

	var dup int64
	if err := r.db.WithContext(ctx).Model(&models.Orderable{}).Where("code = ?", req.Code).Count(&dup).Error; err != nil {
		return models.Orderable{}, fmt.Errorf("inventory: create orderable: %w", err)
	}
	if dup > 0 {
		return models.Orderable{}, fmt.Errorf("inventory: create orderable: %w", ErrDuplicateOrderableCode)
	}

	orderable := models.Orderable{
		ConceptID:       req.ConceptID,
		DepartmentID:    req.DepartmentID,
		Code:            req.Code,
		Price:           req.Price,
		Quantity:        req.Quantity,
		IsPanel:         req.IsPanel,
		IsActive:        true,
		InventoryItemID: req.InventoryItemID,
	}
	if err := r.db.WithContext(ctx).Create(&orderable).Error; err != nil {
		return models.Orderable{}, fmt.Errorf("inventory: create orderable: %w", err)
	}
	return orderable, nil
}
