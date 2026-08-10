package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var encounterSortColumns = map[string]string{
	"encounter_datetime": "encounter_datetime",
}

func (r *Repo) listEncountersQuery(filters models.ListEncountersFilters) *gorm.DB {
	q := r.db.Model(&models.Encounter{}).Where("voided = false")
	if filters.PatientID != "" {
		q = q.Where("patient_id = ?", filters.PatientID)
	}
	if filters.VisitID != 0 {
		q = q.Where("visit_id = ?", filters.VisitID)
	}
	if filters.EncounterTypeID != 0 {
		q = q.Where("encounter_type_id = ?", filters.EncounterTypeID)
	}
	if filters.DepartmentID != 0 {
		q = q.Where("department_id = ?", filters.DepartmentID)
	}
	if filters.Status != "" {
		q = q.Where("status = ?", filters.Status)
	}
	return q
}

// ListEncounters serves "all encounters" and "one patient's encounters"
// (PatientID) — encounters.patient_id is filtered directly, no join through
// Visit needed (see CreateEncounter's own doc comment for why).
func (r *Repo) ListEncounters(ctx context.Context, filters models.ListEncountersFilters, p listquery.Params) (listquery.Page[models.Encounter], error) {
	base := r.listEncountersQuery(filters)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Encounter]{}, fmt.Errorf("visits: list encounters: count: %w", err)
	}

	sortColumn := encounterSortColumns[p.Sort]
	var encounters []models.Encounter
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&encounters).Error
	if err != nil {
		return listquery.Page[models.Encounter]{}, fmt.Errorf("visits: list encounters: %w", err)
	}
	return listquery.NewPage(encounters, total, p, models.EncounterSortOptions, models.ListEncountersFilterOptions), nil
}
