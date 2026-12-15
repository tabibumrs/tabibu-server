package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var appointmentSortColumns = map[string]string{
	"scheduled_at": "scheduled_at",
	"created_at":   "created_at",
}

// CreateAppointment validates the patient via patients.Service, then books.
func (r *Repo) CreateAppointment(ctx context.Context, claims auth.Claims, req models.CreateAppointmentRequest) (models.Appointment, error) {
	if _, err := r.patients.GetPatient(ctx, req.PatientID); err != nil {
		return models.Appointment{}, fmt.Errorf("visits: create appointment: %w", ErrPatientNotFound)
	}
	duration := req.DurationMins
	if duration <= 0 {
		duration = 30
	}
	a := models.Appointment{
		PatientID:     req.PatientID,
		DepartmentID:  req.DepartmentID,
		StaffID:       req.StaffID,
		ScheduledAt:   req.ScheduledAt,
		DurationMins:  duration,
		Status:        enums.AppointmentStatusScheduled,
		BookingOrigin: req.BookingOrigin,
	}
	if claims.UserID != "" && !claims.IsExtension() {
		a.CreatedBy = &claims.UserID
	}
	if err := r.db.WithContext(ctx).Create(&a).Error; err != nil {
		return models.Appointment{}, fmt.Errorf("visits: create appointment: %w", err)
	}
	return a, nil
}

func (r *Repo) GetAppointment(ctx context.Context, id int64) (models.Appointment, error) {
	var a models.Appointment
	err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Appointment{}, ErrAppointmentNotFound
	}
	if err != nil {
		return models.Appointment{}, fmt.Errorf("visits: get appointment: %w", err)
	}
	return a, nil
}

// ListAppointments — includeNames "patient" resolves each appointment's
// patient into page.Included["patient"][patientID], same as ListVisits.
func (r *Repo) ListAppointments(ctx context.Context, f models.ListAppointmentsFilters, p listquery.Params, includeNames []string) (listquery.Page[models.Appointment], error) {
	q := r.db.WithContext(ctx).Model(&models.Appointment{}).Where("voided = false")
	if f.PatientID != "" {
		q = q.Where("patient_id = ?", f.PatientID)
	}
	if f.DepartmentID != 0 {
		q = q.Where("department_id = ?", f.DepartmentID)
	}
	if f.StaffID != "" {
		q = q.Where("staff_id = ?", f.StaffID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.From != nil {
		q = q.Where("scheduled_at >= ?", *f.From)
	}
	if f.To != nil {
		q = q.Where("scheduled_at < ?", *f.To)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Appointment]{}, fmt.Errorf("visits: list appointments: count: %w", err)
	}
	var rows []models.Appointment
	err := q.Session(&gorm.Session{}).
		Order(appointmentSortColumns[p.Sort] + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&rows).Error
	if err != nil {
		return listquery.Page[models.Appointment]{}, fmt.Errorf("visits: list appointments: %w", err)
	}
	page := listquery.NewPage(rows, total, p, models.AppointmentSortOptions, models.ListAppointmentsFilterOptions)
	page.Options.Includes = models.ListAppointmentsIncludeOptions
	if len(includeNames) == 0 || len(rows) == 0 {
		return page, nil
	}
	ids := make([]string, 0, len(rows))
	seen := map[string]bool{}
	for _, a := range rows {
		if !seen[a.PatientID] {
			seen[a.PatientID] = true
			ids = append(ids, a.PatientID)
		}
	}
	included, err := r.resolveVisitIncludes(ctx, includeNames, ids)
	if err != nil {
		return listquery.Page[models.Appointment]{}, fmt.Errorf("visits: list appointments: includes: %w", err)
	}
	page.Included = included
	return page, nil
}

func (r *Repo) UpdateAppointment(ctx context.Context, id int64, req models.UpdateAppointmentRequest) (models.Appointment, error) {
	a, err := r.GetAppointment(ctx, id)
	if err != nil {
		return models.Appointment{}, err
	}
	if a.Status == enums.AppointmentStatusCompleted || a.Status == enums.AppointmentStatusCancelled {
		return models.Appointment{}, ErrAppointmentClosed
	}
	updates := map[string]any{}
	if req.DepartmentID != nil {
		updates["department_id"] = *req.DepartmentID
	}
	if req.StaffID != nil {
		updates["staff_id"] = *req.StaffID
	}
	if req.DurationMins != nil && *req.DurationMins > 0 {
		updates["duration_mins"] = *req.DurationMins
	}
	if req.ScheduledAt != nil && !req.ScheduledAt.Equal(a.ScheduledAt) {
		updates["scheduled_at"] = *req.ScheduledAt
		if a.Status == enums.AppointmentStatusScheduled {
			updates["status"] = enums.AppointmentStatusRescheduled
		}
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if len(updates) > 0 {
		if err := r.db.WithContext(ctx).Model(&models.Appointment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return models.Appointment{}, fmt.Errorf("visits: update appointment: %w", err)
		}
	}
	return r.GetAppointment(ctx, id)
}

func (r *Repo) VoidAppointment(ctx context.Context, id int64) error {
	res := r.db.WithContext(ctx).Model(&models.Appointment{}).
		Where("id = ? AND voided = false", id).Update("voided", true)
	if res.Error != nil {
		return fmt.Errorf("visits: void appointment: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrAppointmentNotFound
	}
	return nil
}

func (r *Repo) CheckInAppointment(ctx context.Context, claims auth.Claims, id int64) (models.Appointment, models.Visit, error) {
	a, err := r.GetAppointment(ctx, id)
	if err != nil {
		return models.Appointment{}, models.Visit{}, err
	}
	if a.Status == enums.AppointmentStatusCompleted || a.Status == enums.AppointmentStatusCancelled {
		return models.Appointment{}, models.Visit{}, ErrAppointmentClosed
	}

	var visit models.Visit
	err = r.db.WithContext(ctx).
		Where("patient_id = ? AND status = ? AND voided = false", a.PatientID, enums.VisitStatusActive).
		First(&visit).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		dept := a.DepartmentID
		visit, err = r.CreateVisit(ctx, claims, models.CreateVisitRequest{PatientID: a.PatientID, DepartmentID: &dept})
	}
	if err != nil {
		return models.Appointment{}, models.Visit{}, fmt.Errorf("visits: check in appointment: %w", err)
	}
	if err := r.db.WithContext(ctx).Model(&models.Appointment{}).Where("id = ?", id).
		Update("status", enums.AppointmentStatusOngoing).Error; err != nil {
		return models.Appointment{}, models.Visit{}, fmt.Errorf("visits: check in appointment: %w", err)
	}
	a.Status = enums.AppointmentStatusOngoing
	return a, visit, nil
}
