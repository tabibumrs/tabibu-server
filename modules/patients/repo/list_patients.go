package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	personsmodels "github.com/tabibumrs/tabibu-server/modules/persons/models"
	visitsmodels "github.com/tabibumrs/tabibu-server/modules/visits/models"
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
	q := r.db
	if !filters.IncludeVoided {
		q = q.Where("patients.voided = false")
	}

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
			Where("LOWER(patient_identifiers.identifier) LIKE ?", like)
		if !filters.IncludeVoided {
			sub = sub.Where("patient_identifiers.voided = false")
		}
		if filters.IdentifierType != "" {
			sub = sub.Joins("JOIN patient_identifier_types ON patient_identifier_types.id = patient_identifiers.identifier_type_id").
				Where("LOWER(patient_identifier_types.name) = LOWER(?)", filters.IdentifierType)
		}
		q = q.Where("patients.id IN (?)", sub.Select("patient_identifiers.patient_id"))
	}

	if filters.VisitTypeID != 0 || filters.DepartmentID != 0 || filters.VisitStatus != "" || filters.CareSetting != "" {
		sub := r.db.Model(&visitsmodels.Visit{})
		if !filters.IncludeVoided {
			sub = sub.Where("voided = false")
		}
		if filters.VisitTypeID != 0 {
			sub = sub.Where("visit_type_id = ?", filters.VisitTypeID)
		}
		if filters.DepartmentID != 0 {
			sub = sub.Where("department_id = ?", filters.DepartmentID)
		}
		if filters.VisitStatus != "" {
			sub = sub.Where("status = ?", filters.VisitStatus)
		}
		if filters.CareSetting != "" {
			sub = sub.Where("care_setting = ?", filters.CareSetting)
		}
		q = q.Where("patients.id IN (?)", sub.Select("patient_id"))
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

// FindPatientIDs returns every patient id matching filters, unpaginated —
// for cross-module callers (e.g. visits' patient-name/identifier search)
// that need the full candidate set for a WHERE...IN, not a paginated
// listing. Reuses listPatientsQuery so this and ListPatients can never
// drift apart.
func (r *Repo) FindPatientIDs(ctx context.Context, filters models.ListFilters) ([]string, error) {
	var ids []string
	err := r.listPatientsQuery(filters).WithContext(ctx).Model(&models.Patient{}).
		Pluck("patients.id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("patients: find patient ids: %w", err)
	}
	return ids, nil
}
