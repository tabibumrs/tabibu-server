package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/patients/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var patientIdentifierSortColumns = map[string]string{
	"id": "id",
}

// CreatePatientIdentifier resolves identifierTypeName against the seeded
// patient_identifier_types catalog ("National ID", "Passport", "Birth
// Certificate" — migration 000009). patient_identifiers has no audit columns.
func (r *Repo) CreatePatientIdentifier(ctx context.Context, patientID, identifierTypeName, identifier string, preferred bool) (models.PatientIdentifier, error) {
	var idType models.PatientIdentifierType
	err := r.db.WithContext(ctx).Where("name = ? AND retired = false", identifierTypeName).First(&idType).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.PatientIdentifier{}, fmt.Errorf("%w: %q", ErrUnknownIdentifierType, identifierTypeName)
		}
		return models.PatientIdentifier{}, fmt.Errorf("patients: resolve identifier type: %w", err)
	}

	pi := models.PatientIdentifier{
		PatientID:        patientID,
		IdentifierTypeID: idType.ID,
		Identifier:       identifier,
		Preferred:        preferred,
	}
	if err := r.db.WithContext(ctx).Create(&pi).Error; err != nil {
		return models.PatientIdentifier{}, fmt.Errorf("patients: create identifier: %w", err)
	}
	return pi, nil
}

func (r *Repo) ListPatientIdentifiers(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.PatientIdentifier], error) {
	base := r.db.WithContext(ctx).Model(&models.PatientIdentifier{}).
		Where("patient_id = ? AND voided = false", patientID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.PatientIdentifier]{}, fmt.Errorf("patients: list identifiers: count: %w", err)
	}

	sortColumn := patientIdentifierSortColumns[p.Sort]
	var ids []models.PatientIdentifier
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&ids).Error
	if err != nil {
		return listquery.Page[models.PatientIdentifier]{}, fmt.Errorf("patients: list identifiers: %w", err)
	}
	return listquery.NewPage(ids, total, p, models.PatientIdentifierSortOptions, nil), nil
}
