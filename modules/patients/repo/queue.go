package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var patientQueueSortColumns = map[string]string{
	"created_at": "created_at",
}

// CreateQueueEntry handles journey §1d "Service Pre-Registration" — the
// caller may set the initial priority (defaults to not_urgent in the
// handler when omitted); full triage-priority *re*-assignment later in the
// visit (§2c) is still a separate, later feature. patient_queues has no
// audit columns.
func (r *Repo) CreateQueueEntry(ctx context.Context, patientID string, visitID int64, service string, departmentID *int64, priority enums.TriagePriority) (models.PatientQueue, error) {
	q := models.PatientQueue{
		VisitID:      visitID,
		DepartmentID: departmentID,
		PatientID:    patientID,
		Service:      service,
		Priority:     priority,
	}
	if err := r.db.WithContext(ctx).Create(&q).Error; err != nil {
		return models.PatientQueue{}, fmt.Errorf("patients: create queue entry: %w", err)
	}
	return q, nil
}

// UpdateQueueEntry applies only the fields req sets, then re-fetches the
// row. Covers journey §2c's deferred triage-priority re-assignment.
func (r *Repo) UpdateQueueEntry(ctx context.Context, id int64, req models.UpdateQueueEntryRequest) (models.PatientQueue, error) {
	updates := map[string]any{}
	if req.Service != nil {
		updates["service"] = *req.Service
	}
	if req.DepartmentID != nil {
		updates["department_id"] = *req.DepartmentID
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}

	var existing models.PatientQueue
	if len(updates) == 0 {
		if err := r.db.WithContext(ctx).Where("id = ?", id).First(&existing).Error; err != nil {
			return models.PatientQueue{}, ErrQueueEntryNotFound
		}
		return existing, nil
	}

	result := r.db.WithContext(ctx).Model(&models.PatientQueue{}).
		Where("id = ?", id).
		Updates(updates)
	if result.Error != nil {
		return models.PatientQueue{}, fmt.Errorf("patients: update queue entry: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.PatientQueue{}, ErrQueueEntryNotFound
	}
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&existing).Error; err != nil {
		return models.PatientQueue{}, fmt.Errorf("patients: update queue entry: refetch: %w", err)
	}
	return existing, nil
}

// ListQueueEntries — patient_queues has no voided/retired column ("no audit
// columns" per CreateQueueEntry's own doc comment), so there's no
// soft-delete filter to apply here, pagination/sort only. filters.PatientID
// is what lets one method serve both "one patient's own queue history"
// (GET /patients/:id/queue) and "everyone currently queued"
// (GET /patients/queue, unfiltered) — same "patient_id as an optional
// filter" shape as clinical's ListVitals.
//
// includeNames: "patient" bulk-resolves each entry's patient (with person
// demographics) into page.Included["patient"][patientID] — the same shape
// visits' ?include=patient uses, so a queue screen never has to lean on a
// separately fetched patients list just to show names and avatars.
func (r *Repo) ListQueueEntries(ctx context.Context, filters models.ListQueueFilters, p listquery.Params, includeNames []string) (listquery.Page[models.PatientQueue], error) {
	page, err := r.listQueuePage(ctx, filters, p)
	if err != nil || len(includeNames) == 0 {
		return page, err
	}
	page.Options.Includes = models.ListQueueIncludeOptions
	if len(page.Data) == 0 {
		return page, nil
	}
	for _, name := range includeNames {
		if name != "patient" {
			continue
		}
		seen := map[string]bool{}
		ids := make([]string, 0, len(page.Data))
		for _, e := range page.Data {
			if !seen[e.PatientID] {
				seen[e.PatientID] = true
				ids = append(ids, e.PatientID)
			}
		}
		patients, err := r.GetPatientsByIDs(ctx, ids)
		if err != nil {
			return listquery.Page[models.PatientQueue]{}, fmt.Errorf("patients: list queue entries: include patient: %w", err)
		}
		vals := make(map[string]any, len(patients))
		for _, pt := range patients {
			vals[pt.ID] = pt
		}
		if page.Included == nil {
			page.Included = map[string]map[string]any{}
		}
		page.Included["patient"] = vals
	}
	return page, nil
}

func (r *Repo) listQueuePage(ctx context.Context, filters models.ListQueueFilters, p listquery.Params) (listquery.Page[models.PatientQueue], error) {
	base := r.db.WithContext(ctx).Model(&models.PatientQueue{})
	if filters.PatientID != "" {
		base = base.Where("patient_id = ?", filters.PatientID)
	}
	if filters.VisitID != 0 {
		base = base.Where("visit_id = ?", filters.VisitID)
	}
	if filters.DepartmentID != 0 {
		base = base.Where("department_id = ?", filters.DepartmentID)
	}
	if filters.Priority != "" {
		base = base.Where("priority = ?", filters.Priority)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.PatientQueue]{}, fmt.Errorf("patients: list queue entries: count: %w", err)
	}

	sortColumn := patientQueueSortColumns[p.Sort]
	var entries []models.PatientQueue
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&entries).Error
	if err != nil {
		return listquery.Page[models.PatientQueue]{}, fmt.Errorf("patients: list queue entries: %w", err)
	}
	return listquery.NewPage(entries, total, p, models.PatientQueueSortOptions, models.ListQueueFilterOptions), nil
}

// DeleteQueueEntriesForVisit hard-deletes every patient_queues row for a
// visit — patient_queues is deliberately ephemeral (no voided column, see
// CreateQueueEntry's own doc comment): once a visit closes, its queue
// entries should be gone, not marked done. Called by visits.Repo.UpdateVisit
// on an active→closed transition (visits already depends on patients.Service
// to validate a patient exists at visit-creation time — this reuses that
// same cross-module boundary, not a new one).
func (r *Repo) DeleteQueueEntriesForVisit(ctx context.Context, visitID int64) error {
	if err := r.db.WithContext(ctx).Where("visit_id = ?", visitID).Delete(&models.PatientQueue{}).Error; err != nil {
		return fmt.Errorf("patients: delete queue entries for visit: %w", err)
	}
	return nil
}
