package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var inventoryItemSortColumns = map[string]string{
	"item_name": "item_name",
}

func (r *Repo) ListInventoryItems(ctx context.Context, filters models.ListInventoryItemsFilters, p listquery.Params) (listquery.Page[models.InventoryItem], error) {
	q := r.db.WithContext(ctx).Model(&models.InventoryItem{}).Where("retired = false")

	if filters.Query != "" {
		like := "%" + filters.Query + "%"
		q = q.Where("item_name ILIKE ? OR item_code ILIKE ?", like, like)
	}
	if filters.DepartmentID != 0 {
		q = q.Where("department_id = ?", filters.DepartmentID)
	}
	if filters.Category != "" {
		q = q.Where("category = ?", filters.Category)
	}
	if filters.DrugID != "" {
		q = q.Where("drug_id = ?", filters.DrugID)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.InventoryItem]{}, fmt.Errorf("inventory: list inventory items: count: %w", err)
	}

	var items []models.InventoryItem
	err := q.Session(&gorm.Session{}).
		Order(p.OrderClause(inventoryItemSortColumns, "item_name")).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&items).Error
	if err != nil {
		return listquery.Page[models.InventoryItem]{}, fmt.Errorf("inventory: list inventory items: %w", err)
	}
	return listquery.NewPage(items, total, p, models.InventoryItemSortOptions, models.ListInventoryItemsFilterOptions), nil
}
