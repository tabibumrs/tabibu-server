package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var visitSortColumns = map[string]string{
	"date_started": "date_started",
}

func (r *Repo) ListVisitsForPatient(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.Visit], error) {
	base := r.db.WithContext(ctx).Model(&models.Visit{}).Where("patient_id = ? AND voided = false", patientID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Visit]{}, fmt.Errorf("visits: list visits for patient: count: %w", err)
	}

	sortColumn := visitSortColumns[p.Sort]
	var visits []models.Visit
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&visits).Error
	if err != nil {
		return listquery.Page[models.Visit]{}, fmt.Errorf("visits: list visits for patient: %w", err)
	}
	return listquery.NewPage(visits, total, p, models.VisitSortOptions, nil), nil
}
