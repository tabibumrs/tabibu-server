package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CreateNextOfKin creates both the kin's own Person row and a Relationship
// linking personID -> kin, transactionally, resolved server-side to the
// seeded "Next of Kin" relationship_types row (see migration 000009).
func (r *Repo) CreateNextOfKin(ctx context.Context, claims auth.Claims, personID string, req models.NextOfKinRequest) (models.NextOfKinResult, error) {
	var result models.NextOfKinResult

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var relType models.RelationshipType
		if err := tx.Where("a_is_to_b = ?", "Next of Kin").First(&relType).Error; err != nil {
			return fmt.Errorf("%w: %v", ErrUnknownRelationshipType, err)
		}

		kin := models.Person{
			ID:           uuid.New().String(),
			Sex:          enums.SexUnknown,
			GivenName:    req.GivenName,
			FamilyName:   req.FamilyName,
			PrimaryPhone: &req.Phone,
			CreatedBy:    &claims.UserID,
		}
		if err := tx.Create(&kin).Error; err != nil {
			return fmt.Errorf("insert kin person: %w", err)
		}

		rel := models.Relationship{
			PersonA:            personID,
			PersonB:            kin.ID,
			RelationshipTypeID: relType.ID,
			IsEmergencyContact: req.IsEmergencyContact,
			IsNextOfKin:        true,
		}
		if err := tx.Create(&rel).Error; err != nil {
			return fmt.Errorf("insert relationship: %w", err)
		}

		result = models.NextOfKinResult{Person: kin, Relationship: rel}
		return nil
	})
	if err != nil {
		return models.NextOfKinResult{}, fmt.Errorf("persons: create next of kin: %w", err)
	}
	return result, nil
}
