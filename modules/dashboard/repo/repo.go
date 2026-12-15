package repo

import (
	"context"
	"time"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
	"gorm.io/gorm"
)

// Repository is read-only aggregate SQL over other modules' tables — the
// dashboard owns no tables of its own. One method per section.
type Repository interface {
	PatientsSection(ctx context.Context, r models.Range) (models.PatientsSection, error)
	QueueSection(ctx context.Context, r models.Range) (models.QueueSection, error)
	VisitsSection(ctx context.Context, r models.Range) (models.VisitsSection, error)
	AppointmentsSection(ctx context.Context, r models.Range, now time.Time) (models.AppointmentsSection, error)
	OrdersSection(ctx context.Context, r models.Range) (models.OrdersSection, error)
	BillingSection(ctx context.Context, r models.Range) (models.BillingSection, error)
	InventorySection(ctx context.Context, r models.Range, now time.Time) (models.InventorySection, error)
	AdminSection(ctx context.Context, r models.Range, now time.Time) (models.AdminSection, error)
}

type Repo struct{ db *gorm.DB }

var _ Repository = (*Repo)(nil)

func New(database *db.DB) *Repo { return &Repo{db: database.ORM} }

// dayCount is one row of a per-day GROUP BY.
type dayCount struct {
	Day   string  `gorm:"column:day"`
	Value float64 `gorm:"column:value"`
}

// series lines per-day rows up against the range's days (missing days → 0).
func series(r models.Range, rows []dayCount) []float64 {
	by := make(map[string]float64, len(rows))
	for _, row := range rows {
		by[row.Day] = row.Value
	}
	out := make([]float64, len(r.Days))
	for i, d := range r.Days {
		out[i] = by[d.Format("2006-01-02")]
	}
	return out
}

func sum(xs []float64) float64 {
	var t float64
	for _, x := range xs {
		t += x
	}
	return t
}

// change is the percent move from prev to cur, nil when prev is zero.
func change(cur, prev float64) *float64 {
	if prev == 0 {
		return nil
	}
	c := float64(int(((cur-prev)/prev)*1000)) / 10
	return &c
}

// prev is the equally long window just before r.
func prev(r models.Range) (time.Time, time.Time) {
	span := r.To.Sub(r.From)
	return r.From.Add(-span), r.From
}

// perDay runs `SELECT date_trunc('day', <col>) AS day, <agg> AS value FROM
// ... WHERE <col> in range` for a base query and returns the series plus the
// previous period's total, which is what most metrics are made of.
func (r *Repo) perDay(ctx context.Context, rg models.Range, base func() *gorm.DB, col, agg string) ([]float64, float64, error) {
	var rows []dayCount
	err := base().WithContext(ctx).
		Select(rg.LocalDay(col)+" AS day, "+agg+" AS value").
		Where(col+" >= ? AND "+col+" < ?", rg.From, rg.To).
		Group("day").Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	pFrom, pTo := prev(rg)
	var prevTotal float64
	err = base().WithContext(ctx).
		Select("COALESCE("+agg+", 0)").
		Where(col+" >= ? AND "+col+" < ?", pFrom, pTo).
		Scan(&prevTotal).Error
	if err != nil {
		return nil, 0, err
	}
	return series(rg, rows), prevTotal, nil
}
