package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var visitTypeSortColumns = map[string]string{
	"name": "name",
}

func (r *Repo) listVisitTypesQuery(filters models.ListVisitTypesFilters) *gorm.DB {
	q := r.db.Model(&models.VisitType{})
	if !filters.IncludeRetired {
		q = q.Where("retired = false")
	}
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", like, like)
	}
	return q
}

func (r *Repo) ListVisitTypes(ctx context.Context, filters models.ListVisitTypesFilters, p listquery.Params) (listquery.Page[models.VisitType], error) {
	var total int64
	if err := r.listVisitTypesQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.VisitType]{}, fmt.Errorf("visits: list visit types: count: %w", err)
	}

	sortColumn := visitTypeSortColumns[p.Sort]
	var types []models.VisitType
	err := r.listVisitTypesQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&types).Error
	if err != nil {
		return listquery.Page[models.VisitType]{}, fmt.Errorf("visits: list visit types: %w", err)
	}
	return listquery.NewPage(types, total, p, models.ListVisitTypesSortOptions, models.ListVisitTypesFilterOptions), nil
}

// resolveVisitTypeIDs looks up visit type ids by name (case-insensitive
// substring against name/description, reusing listVisitTypesQuery so this
// and ListVisitTypes can never drift) — backs ListVisits' name-based
// --visit-type filter for callers that don't already know the id.
func (r *Repo) resolveVisitTypeIDs(ctx context.Context, name string) ([]int, error) {
	var ids []int
	err := r.listVisitTypesQuery(models.ListVisitTypesFilters{Query: name}).WithContext(ctx).
		Pluck("id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("visits: resolve visit type: %w", err)
	}
	return ids, nil
}
