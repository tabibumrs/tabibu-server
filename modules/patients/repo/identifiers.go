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

// resolveIdentifierTypeID looks up name against the seeded
// patient_identifier_types catalog ("National ID", "Passport", "Birth
// Certificate" — migration 000009), shared by both Create and Update.
func (r *Repo) resolveIdentifierTypeID(ctx context.Context, name string) (int, error) {
	var idType models.PatientIdentifierType
	err := r.db.WithContext(ctx).Where("name = ? AND retired = false", name).First(&idType).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, fmt.Errorf("%w: %q", ErrUnknownIdentifierType, name)
		}
		return 0, fmt.Errorf("patients: resolve identifier type: %w", err)
	}
	return idType.ID, nil
}

// CreatePatientIdentifier resolves req.IdentifierType against the seeded
// patient_identifier_types catalog. patient_identifiers has no audit columns.
func (r *Repo) CreatePatientIdentifier(ctx context.Context, patientID string, req models.CreateIdentifierRequest) (models.PatientIdentifier, error) {
	typeID, err := r.resolveIdentifierTypeID(ctx, req.IdentifierType)
	if err != nil {
		return models.PatientIdentifier{}, err
	}

	pi := models.PatientIdentifier{
		PatientID:        patientID,
		IdentifierTypeID: typeID,
		Identifier:       req.Identifier,
		Preferred:        req.Preferred,
	}
	if err := r.db.WithContext(ctx).Create(&pi).Error; err != nil {
		return models.PatientIdentifier{}, fmt.Errorf("patients: create identifier: %w", err)
	}
	return pi, nil
}

// UpdateIdentifier applies only the fields req sets, then re-fetches the
// row. IdentifierType, when provided, is re-resolved the same way Create
// does.
func (r *Repo) UpdateIdentifier(ctx context.Context, id int64, req models.UpdateIdentifierRequest) (models.PatientIdentifier, error) {
	updates := map[string]any{}
	if req.IdentifierType != nil {
		typeID, err := r.resolveIdentifierTypeID(ctx, *req.IdentifierType)
		if err != nil {
			return models.PatientIdentifier{}, err
		}
		updates["identifier_type_id"] = typeID
	}
	if req.Identifier != nil {
		updates["identifier"] = *req.Identifier
	}
	if req.Preferred != nil {
		updates["preferred"] = *req.Preferred
	}

	var existing models.PatientIdentifier
	if len(updates) == 0 {
		if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&existing).Error; err != nil {
			return models.PatientIdentifier{}, ErrIdentifierNotFound
		}
		return existing, nil
	}

	result := r.db.WithContext(ctx).Model(&models.PatientIdentifier{}).
		Where("id = ? AND voided = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.PatientIdentifier{}, fmt.Errorf("patients: update identifier: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.PatientIdentifier{}, ErrIdentifierNotFound
	}
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&existing).Error; err != nil {
		return models.PatientIdentifier{}, fmt.Errorf("patients: update identifier: refetch: %w", err)
	}
	return existing, nil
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
