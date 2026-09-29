package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/orders/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var drugSortColumns = map[string]string{
	"generic_name": "generic_name",
}

// ListDrugs backs both this module's own create-order drug async-select and
// a future pharmacy department screen's own drug search.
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
		return listquery.Page[models.Drug]{}, fmt.Errorf("orders: list drugs: count: %w", err)
	}

	sortColumn := drugSortColumns[p.Sort]
	var drugs []models.Drug
	err := q.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&drugs).Error
	if err != nil {
		return listquery.Page[models.Drug]{}, fmt.Errorf("orders: list drugs: %w", err)
	}
	return listquery.NewPage(drugs, total, p, models.DrugSortOptions, models.ListDrugsFilterOptions), nil
}

func (r *Repo) GetDrug(ctx context.Context, id string) (models.Drug, error) {
	var drug models.Drug
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&drug).Error; err != nil {
		return models.Drug{}, fmt.Errorf("orders: get drug: %w", ErrDrugNotFound)
	}
	return drug, nil
}
