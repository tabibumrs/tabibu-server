package repo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
	"gorm.io/gorm"
)

func (r *Repo) AppointmentsSection(ctx context.Context, rg models.Range, now time.Time) (models.AppointmentsSection, error) {
	var out models.AppointmentsSection
	appts := func() *gorm.DB {
		return r.db.Table("appointments").Where("voided = false AND status <> 'cancelled'")
	}
	booked, prevBooked, err := r.perDay(ctx, rg, appts, "scheduled_at", "COUNT(*)")
	if err != nil {
		return out, fmt.Errorf("dashboard: appointments: series: %w", err)
	}

	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dayEnd := dayStart.AddDate(0, 0, 1)
	var today, upcoming int64
	if err := appts().WithContext(ctx).Where("scheduled_at >= ? AND scheduled_at < ?", dayStart, dayEnd).Count(&today).Error; err != nil {
		return out, fmt.Errorf("dashboard: appointments: today: %w", err)
	}
	if err := appts().WithContext(ctx).Where("scheduled_at >= ? AND scheduled_at < ?", dayEnd, dayEnd.AddDate(0, 0, 7)).Count(&upcoming).Error; err != nil {
		return out, fmt.Errorf("dashboard: appointments: upcoming: %w", err)
	}
	out.Today = models.Metric{Value: float64(today), Series: booked, Change: change(sum(booked), prevBooked)}
	out.Upcoming = models.Metric{Value: float64(upcoming)}

	const listSQL = `
		SELECT a.id, a.patient_id, pe.given_name, pe.family_name, pe.photo_url,
		       COALESCE(d.name, '') AS department, a.scheduled_at, a.duration_mins, a.status::text AS status
		FROM appointments a
		JOIN patients p ON p.id = a.patient_id
		JOIN persons pe ON pe.id = p.id
		LEFT JOIN departments d ON d.id = a.department_id
		WHERE a.voided = false AND a.status <> 'cancelled' AND a.scheduled_at >= ? AND a.scheduled_at < ?
		ORDER BY a.scheduled_at`
	if err := r.db.WithContext(ctx).Raw(listSQL+" LIMIT 12", dayStart, dayEnd).Scan(&out.List).Error; err != nil {
		return out, fmt.Errorf("dashboard: appointments: list: %w", err)
	}
	// Up next: the earliest still-to-come booking (already checked-in or
	// closed ones don't count), from now on.
	nextSQL := strings.Replace(listSQL, "a.status <> 'cancelled'", "a.status IN ('scheduled','rescheduled')", 1)
	var next []models.AppointmentItem
	if err := r.db.WithContext(ctx).Raw(nextSQL+" LIMIT 1", now, now.AddDate(0, 1, 0)).Scan(&next).Error; err != nil {
		return out, fmt.Errorf("dashboard: appointments: next: %w", err)
	}
	if len(next) > 0 {
		out.Next = &next[0]
	}
	return out, nil
}
