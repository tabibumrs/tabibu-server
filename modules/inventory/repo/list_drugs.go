package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/inventory/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var drugSortColumns = map[string]string{
	"generic_name": "generic_name",
}

// ListDrugs backs this module's own create-drug/create-item forms and
// orders' create-order drug async-select.
func (r *Repo) ListDrugs(ctx context.Context, filters models.ListDrugsFilters, p listquery.Params) (listquery.Page[models.Drug], error) {
	q := r.db.WithContext(ctx).Model(&models.Drug{})

	if filters.Query != "" {
		q = q.Where("generic_name ILIKE ?", "%"+filters.Query+"%")
	}
	if filters.IsActive != nil {
		q = q.Where("is_active = ?", *filters.IsActive)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Drug]{}, fmt.Errorf("inventory: list drugs: count: %w", err)
	}

	var drugs []models.Drug
	err := q.Session(&gorm.Session{}).
		Order(p.OrderClause(drugSortColumns, "generic_name")).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&drugs).Error
	if err != nil {
		return listquery.Page[models.Drug]{}, fmt.Errorf("inventory: list drugs: %w", err)
	}
	return listquery.NewPage(drugs, total, p, models.DrugSortOptions, models.ListDrugsFilterOptions), nil
}

func (r *Repo) GetDrug(ctx context.Context, id string) (models.Drug, error) {
	var drug models.Drug
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&drug).Error; err != nil {
		return models.Drug{}, fmt.Errorf("inventory: get drug: %w", ErrDrugNotFound)
	}
	return drug, nil
}
