package repo

import (
	"context"
	"fmt"
	"strings"

	personsmodels "github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var patientSortColumns = map[string]string{
	"created_at": "patients.created_at",
}

// listPatientsQuery builds the filtered (not yet paginated/ordered) query,
// called separately for the Count and the Find so GORM's chain-mutation
// doesn't leak conditions from one into the other.
func (r *Repo) listPatientsQuery(filters models.ListFilters) *gorm.DB {
	q := r.db.Where("patients.voided = false")

	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		sub := r.db.Model(&personsmodels.Person{}).
			Where("LOWER(given_name) LIKE ? OR LOWER(family_name) LIKE ? OR primary_phone LIKE ?", like, like, "%"+filters.Query+"%").
			Select("id")
		q = q.Where("patients.id IN (?)", sub)
	}

	if filters.Identifier != "" {
		like := "%" + strings.ToLower(filters.Identifier) + "%"
		sub := r.db.Model(&models.PatientIdentifier{}).
			Where("LOWER(identifier) LIKE ? AND voided = false", like).
			Select("patient_id")
		q = q.Where("patients.id IN (?)", sub)
	}

	return q
}

// ListPatients matches query against name/phone (journey §1a "by name...
// phone") and, separately, identifier against a registered patient
// identifier (journey §1a "by ID number") — kept as two distinct params so
// a phone-number substring can't accidentally match an ID number or vice
// versa. "Patient ID" (the doc's third criterion) is already covered by
// GetPatient's direct-by-uuid lookup.
func (r *Repo) ListPatients(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Patient], error) {
	var total int64
	if err := r.listPatientsQuery(filters).WithContext(ctx).Model(&models.Patient{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Patient]{}, fmt.Errorf("patients: list: count: %w", err)
	}

	sortColumn := patientSortColumns[p.Sort]
	var patients []models.Patient
	err := r.listPatientsQuery(filters).WithContext(ctx).
		Preload("Person").
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&patients).Error
	if err != nil {
		return listquery.Page[models.Patient]{}, fmt.Errorf("patients: list: %w", err)
	}
	return listquery.NewPage(patients, total, p, models.ListSortOptions, models.ListFilterOptions), nil
}
