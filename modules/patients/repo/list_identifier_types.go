package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var identifierTypeSortColumns = map[string]string{
	"name": "name",
}

func (r *Repo) listIdentifierTypesQuery(filters models.ListIdentifierTypesFilters) *gorm.DB {
	q := r.db.Model(&models.PatientIdentifierType{})
	if !filters.IncludeRetired {
		q = q.Where("retired = false")
	}
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", like, like)
	}
	return q
}

func (r *Repo) ListIdentifierTypes(ctx context.Context, filters models.ListIdentifierTypesFilters, p listquery.Params) (listquery.Page[models.PatientIdentifierType], error) {
	var total int64
	if err := r.listIdentifierTypesQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.PatientIdentifierType]{}, fmt.Errorf("patients: list identifier types: count: %w", err)
	}

	sortColumn := identifierTypeSortColumns[p.Sort]
	var types []models.PatientIdentifierType
	err := r.listIdentifierTypesQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&types).Error
	if err != nil {
		return listquery.Page[models.PatientIdentifierType]{}, fmt.Errorf("patients: list identifier types: %w", err)
	}
	return listquery.NewPage(types, total, p, models.ListIdentifierTypesSortOptions, models.ListIdentifierTypesFilterOptions), nil
}
