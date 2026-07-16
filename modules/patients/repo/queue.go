package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var patientQueueSortColumns = map[string]string{
	"created_at": "created_at",
}

// CreateQueueEntry handles journey §1d "Service Pre-Registration" — Priority
// is deliberately not settable here (stays at its DB default, not_urgent);
// triage-priority assignment (§2c) is a separate, later feature.
// patient_queues has no audit columns.
func (r *Repo) CreateQueueEntry(ctx context.Context, patientID string, visitID int64, service string, departmentID *int64) (models.PatientQueue, error) {
	q := models.PatientQueue{
		VisitID:      visitID,
		DepartmentID: departmentID,
		PatientID:    patientID,
		Service:      service,
	}
	if err := r.db.WithContext(ctx).Create(&q).Error; err != nil {
		return models.PatientQueue{}, fmt.Errorf("patients: create queue entry: %w", err)
	}
	return q, nil
}

// ListQueueEntriesForPatient — patient_queues has no voided/retired column
// ("no audit columns" per CreateQueueEntry's own doc comment), so there's no
// soft-delete filter to apply here, pagination/sort only.
func (r *Repo) ListQueueEntriesForPatient(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.PatientQueue], error) {
	base := r.db.WithContext(ctx).Model(&models.PatientQueue{}).Where("patient_id = ?", patientID)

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
	return listquery.NewPage(entries, total, p, models.PatientQueueSortOptions, nil), nil
}
