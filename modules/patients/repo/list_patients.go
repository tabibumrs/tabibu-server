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
//
// includeNames requests bulk-resolved ?include= data — nil/empty (the
// common case, e.g. pkg/extension/services/patients.go's own call) runs
// listPatientsPage directly against r.db exactly as before this parameter
// existed, no transaction overhead. Non-empty wraps the same query plus
// resolveIncludes in a single transaction, so the page and its includes
// read one consistent DB snapshot instead of two separate pool checkouts.
func (r *Repo) ListPatients(ctx context.Context, filters models.ListFilters, p listquery.Params, includeNames []string) (listquery.Page[models.Patient], error) {
	if len(includeNames) == 0 {
		return r.listPatientsPage(ctx, r.db, filters, p)
	}

	var page listquery.Page[models.Patient]
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		page, err = r.listPatientsPage(ctx, tx, filters, p)
		if err != nil {
			return err
		}
		if len(page.Data) == 0 {
			return nil
		}
		ids := make([]string, len(page.Data))
		for i, pt := range page.Data {
			ids[i] = pt.ID
		}
		txRepo := &Repo{db: tx, persons: r.persons}
		included, err := txRepo.resolveIncludes(ctx, includeNames, ids)
		if err != nil {
			return err
		}
		page.Included = included
		return nil
	})
	if err != nil {
		return listquery.Page[models.Patient]{}, err
	}
	page.Options.Includes = models.ListPatientsIncludeOptions
	return page, nil
}

// listPatientsPage is ListPatients' own query logic, factored out so it can
// run against either r.db directly (no includes requested) or a
// transaction's tx (includes requested) — db is whichever connection the
// caller decided on; listPatientsQuery itself always reads from r.db, so
// this binds a *Repo{db: db} wrapper before calling it rather than adding a
// db parameter to every query-builder method.
func (r *Repo) listPatientsPage(ctx context.Context, db *gorm.DB, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Patient], error) {
	dbRepo := &Repo{db: db, persons: r.persons}

	var total int64
	if err := dbRepo.listPatientsQuery(filters).WithContext(ctx).Model(&models.Patient{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Patient]{}, fmt.Errorf("patients: list: count: %w", err)
	}

	sortColumn := patientSortColumns[p.Sort]
	var patients []models.Patient
	err := dbRepo.listPatientsQuery(filters).WithContext(ctx).
		Preload("Person").
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&patients).Error
	if err != nil {
		return listquery.Page[models.Patient]{}, fmt.Errorf("patients: list: %w", err)
	}
	return listquery.NewPage(patients, total, p, models.ListSortOptions, models.ListFilterOptions), nil
}

// GetPatientsByIDs bulk-fetches patients (with Person preloaded) for a
// batch of ids in one query — the reverse-direction counterpart to
// activeVisitsForPatients (that one resolves visits for a batch of
// patients; this resolves patients for a batch of ids some other module
// already has, e.g. visits' own ?include=patient on GET /visits).
func (r *Repo) GetPatientsByIDs(ctx context.Context, ids []string) ([]models.Patient, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var patients []models.Patient
	err := r.db.WithContext(ctx).
		Where("id IN (?) AND voided = false", ids).
		Preload("Person").
		Find(&patients).Error
	if err != nil {
		return nil, fmt.Errorf("patients: get patients by ids: %w", err)
	}
	return patients, nil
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
