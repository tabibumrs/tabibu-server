package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var allergiesSortColumns = map[string]string{
	"created_at": "created_at",
}

// ListAllergies lists one patient's own allergies, most-recent first — this
// is always patient-scoped (unlike ListVitals' optional patient_id filter),
// so there's no "everyone" mode to support.
func (r *Repo) ListAllergies(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.AllergyEntry], error) {
	base := r.db.WithContext(ctx).Model(&models.PatientAllergy{}).
		Where("patient_id = ? AND voided = false", patientID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.AllergyEntry]{}, fmt.Errorf("clinical: list allergies: count: %w", err)
	}

	sortColumn := allergiesSortColumns[p.Sort]
	var rows []models.PatientAllergy
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&rows).Error
	if err != nil {
		return listquery.Page[models.AllergyEntry]{}, fmt.Errorf("clinical: list allergies: %w", err)
	}
	if len(rows) == 0 {
		return listquery.NewPage[models.AllergyEntry](nil, total, p, models.AllergiesSortOptions, nil), nil
	}

	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	names, err := r.allergyConceptNamesByID(ctx, ids)
	if err != nil {
		return listquery.Page[models.AllergyEntry]{}, err
	}

	entries := make([]models.AllergyEntry, len(rows))
	for i, row := range rows {
		entries[i] = toAllergyEntry(row, names[row.ID])
	}
	return listquery.NewPage(entries, total, p, models.AllergiesSortOptions, nil), nil
}
