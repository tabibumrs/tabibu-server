package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
	"gorm.io/gorm"
)

// QueueSection — patient_queues only ever holds who is waiting right now
// (rows are deleted when the visit closes), so the headline is live; its
// series is arrivals per day across the range.
func (r *Repo) QueueSection(ctx context.Context, rg models.Range) (models.QueueSection, error) {
	var out models.QueueSection
	var stats struct {
		Waiting float64 `gorm:"column:waiting"`
		Longest float64 `gorm:"column:longest"`
		Average float64 `gorm:"column:average"`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS waiting,
		       COALESCE(EXTRACT(EPOCH FROM MAX(now() - created_at)) / 60, 0) AS longest,
		       COALESCE(EXTRACT(EPOCH FROM AVG(now() - created_at)) / 60, 0) AS average
		FROM patient_queues`).Scan(&stats).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: queue: %w", err)
	}
	arrivals, prevArrivals, err := r.perDay(ctx, rg, func() *gorm.DB { return r.db.Table("patient_queues") }, "created_at", "COUNT(*)")
	if err != nil {
		return out, fmt.Errorf("dashboard: queue: arrivals: %w", err)
	}
	out.Waiting = models.Metric{Value: stats.Waiting, Series: arrivals, Change: change(sum(arrivals), prevArrivals)}
	out.LongestWaitMins = float64(int(stats.Longest))
	out.AverageWaitMins = float64(int(stats.Average))

	err = r.db.WithContext(ctx).Raw(`
		SELECT priority::text AS name, COUNT(*) AS value
		FROM patient_queues GROUP BY 1
		ORDER BY array_position(ARRAY['emergency','urgent','not_urgent'], priority::text)`).
		Scan(&out.ByPriority).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: queue: by priority: %w", err)
	}
	return out, nil
}
