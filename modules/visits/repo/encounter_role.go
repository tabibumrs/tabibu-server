package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var encounterRoleSortColumns = map[string]string{
	"name": "name",
}

func (r *Repo) listEncounterRolesQuery(filters models.ListEncounterRolesFilters) *gorm.DB {
	q := r.db.Model(&models.EncounterRole{})
	if !filters.IncludeRetired {
		q = q.Where("retired = false")
	}
	if filters.Query != "" {
		q = q.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(filters.Query)+"%")
	}
	return q
}

// ListEncounterRoles backs GET /encounters/roles — a UI fetches this to
// render the role <select> when assigning a provider to an encounter.
func (r *Repo) ListEncounterRoles(ctx context.Context, filters models.ListEncounterRolesFilters, p listquery.Params) (listquery.Page[models.EncounterRole], error) {
	var total int64
	if err := r.listEncounterRolesQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.EncounterRole]{}, fmt.Errorf("visits: list encounter roles: count: %w", err)
	}

	sortColumn := encounterRoleSortColumns[p.Sort]
	var roles []models.EncounterRole
	err := r.listEncounterRolesQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&roles).Error
	if err != nil {
		return listquery.Page[models.EncounterRole]{}, fmt.Errorf("visits: list encounter roles: %w", err)
	}
	return listquery.NewPage(roles, total, p, models.EncounterRoleSortOptions, models.ListEncounterRolesFilterOptions), nil
}

// CreateEncounterRole lets a hospital declare a new encounter role (e.g.
// "Attending Physician", "Scrub Nurse") — AddEncounterProvider already
// resolves encounter_role_id against this catalog, so a newly-created role
// is immediately usable with no other backend change.
func (r *Repo) CreateEncounterRole(ctx context.Context, name string) (models.EncounterRole, error) {
	role := models.EncounterRole{Name: name}
	if err := r.db.WithContext(ctx).Create(&role).Error; err != nil {
		return models.EncounterRole{}, fmt.Errorf("visits: create encounter role: %w", err)
	}
	return role, nil
}
