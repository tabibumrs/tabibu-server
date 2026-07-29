package repo

import (
	"context"
	"fmt"

	patientsmodels "github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var visitSortColumns = map[string]string{
	"date_started": "date_started",
}

// listVisitsQuery takes the already-resolved id lists from search-style
// filters (nil when the corresponding search wasn't requested) — it never
// calls patients.Service or resolveVisitTypeIDs itself, so it stays a plain,
// error-free query builder.
func (r *Repo) listVisitsQuery(filters models.ListVisitsFilters, resolvedPatientIDs []string, resolvedVisitTypeIDs []int) *gorm.DB {
	q := r.db.Model(&models.Visit{}).Where("voided = false")

	if filters.PatientID != "" {
		q = q.Where("patient_id = ?", filters.PatientID)
	}
	if resolvedPatientIDs != nil {
		q = q.Where("patient_id IN (?)", resolvedPatientIDs)
	}
	if filters.VisitTypeID != 0 {
		q = q.Where("visit_type_id = ?", filters.VisitTypeID)
	}
	if resolvedVisitTypeIDs != nil {
		q = q.Where("visit_type_id IN (?)", resolvedVisitTypeIDs)
	}
	if filters.DepartmentID != 0 {
		q = q.Where("department_id = ?", filters.DepartmentID)
	}
	if filters.Status != "" {
		q = q.Where("status = ?", filters.Status)
	}
	if filters.CareSetting != "" {
		q = q.Where("care_setting = ?", filters.CareSetting)
	}
	return q
}

// ListVisits serves "all visits", "one patient's visits" (PatientID), and
// "visits matching a search" (PatientQuery/PatientIdentifier and
// VisitTypeName, each resolved to an id set before the main query rather
// than joined directly) — whichever filters the caller sets.
func (r *Repo) ListVisits(ctx context.Context, filters models.ListVisitsFilters, p listquery.Params) (listquery.Page[models.Visit], error) {
	// Resolve the patient name/identifier search once, up front, so a
	// zero-match search short-circuits to an empty page instead of running
	// `patient_id IN ()` — GORM/Postgres don't handle an empty IN-list
	// cleanly. resolvedPatientIDs stays nil (no additional filter) when
	// neither PatientQuery nor PatientIdentifier was set.
	var resolvedPatientIDs []string
	if filters.PatientQuery != "" || filters.PatientIdentifier != "" {
		ids, err := r.patients.FindPatientIDs(ctx, patientsmodels.ListFilters{
			Query:          filters.PatientQuery,
			Identifier:     filters.PatientIdentifier,
			IdentifierType: filters.PatientIdentifierType,
		})
		if err != nil {
			return listquery.Page[models.Visit]{}, fmt.Errorf("visits: list visits: %w", err)
		}
		if len(ids) == 0 {
			return listquery.NewPage[models.Visit](nil, 0, p, models.VisitSortOptions, models.ListVisitsFilterOptions), nil
		}
		resolvedPatientIDs = ids
	}

	// Same short-circuit treatment for the name-based visit-type filter —
	// see resolveVisitTypeIDs' doc comment for why VisitTypeID stays the
	// preferred filter for callers that already have the id.
	var resolvedVisitTypeIDs []int
	if filters.VisitTypeName != "" {
		ids, err := r.resolveVisitTypeIDs(ctx, filters.VisitTypeName)
		if err != nil {
			return listquery.Page[models.Visit]{}, fmt.Errorf("visits: list visits: %w", err)
		}
		if len(ids) == 0 {
			return listquery.NewPage[models.Visit](nil, 0, p, models.VisitSortOptions, models.ListVisitsFilterOptions), nil
		}
		resolvedVisitTypeIDs = ids
	}

	base := r.listVisitsQuery(filters, resolvedPatientIDs, resolvedVisitTypeIDs)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Visit]{}, fmt.Errorf("visits: list visits: count: %w", err)
	}

	sortColumn := visitSortColumns[p.Sort]
	var visits []models.Visit
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&visits).Error
	if err != nil {
		return listquery.Page[models.Visit]{}, fmt.Errorf("visits: list visits: %w", err)
	}
	return listquery.NewPage(visits, total, p, models.VisitSortOptions, models.ListVisitsFilterOptions), nil
}
