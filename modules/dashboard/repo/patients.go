package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/dashboard/models"
	"gorm.io/gorm"
)

func (r *Repo) PatientsSection(ctx context.Context, rg models.Range) (models.PatientsSection, error) {
	var out models.PatientsSection
	patients := func() *gorm.DB { return r.db.Table("patients").Where("voided = false") }

	newSeries, prevNew, err := r.perDay(ctx, rg, patients, "created_at", "COUNT(*)")
	if err != nil {
		return out, fmt.Errorf("dashboard: patients: new: %w", err)
	}
	cur := sum(newSeries)
	out.New = models.Metric{Value: cur, Change: change(cur, prevNew), Series: newSeries}

	var total, totalBefore int64
	if err := patients().WithContext(ctx).Count(&total).Error; err != nil {
		return out, fmt.Errorf("dashboard: patients: total: %w", err)
	}
	if err := patients().WithContext(ctx).Where("created_at < ?", rg.From).Count(&totalBefore).Error; err != nil {
		return out, fmt.Errorf("dashboard: patients: total before: %w", err)
	}
	out.Total = models.Metric{Value: float64(total), Change: change(float64(total), float64(totalBefore))}

	// Visits per day, split by whether the patient was registered that day.
	type row struct {
		Day       string  `gorm:"column:day"`
		NewCount  float64 `gorm:"column:new_count"`
		Returning float64 `gorm:"column:returning"`
	}
	var rows []row
	vDay, pDay := rg.LocalDay("v.date_started"), rg.LocalDay("p.created_at")
	err = r.db.WithContext(ctx).Raw(`
		SELECT `+vDay+` AS day,
		       COUNT(*) FILTER (WHERE `+pDay+` = `+vDay+`) AS new_count,
		       COUNT(*) FILTER (WHERE `+pDay+` < `+vDay+`) AS returning
		FROM visits v JOIN patients p ON p.id = v.patient_id
		WHERE v.voided = false AND v.date_started >= ? AND v.date_started < ?
		GROUP BY 1`, rg.From, rg.To).Scan(&rows).Error
	if err != nil {
		return out, fmt.Errorf("dashboard: patients: flow: %w", err)
	}
	byDay := map[string]row{}
	for _, x := range rows {
		byDay[x.Day] = x
	}
	out.FlowNew = make([]float64, len(rg.Days))
	out.FlowReturning = make([]float64, len(rg.Days))
	for i, d := range rg.Days {
		x := byDay[d.Format("2006-01-02")]
		out.FlowNew[i], out.FlowReturning[i] = x.NewCount, x.Returning
	}
	return out, nil
}
