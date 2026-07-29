package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"gorm.io/gorm"
)

// ErrRelationshipNotFound is returned by UpdateRelationship when the target
// row doesn't exist or is already voided.
var ErrRelationshipNotFound = errors.New("persons: relationship not found")

// CreateNextOfKin creates a Relationship linking personID -> kin,
// transactionally, reusing an existing Person row for the kin via
// MatchOrCreatePerson rather than always inserting a new one.
// RelationshipTypeID, when supplied, is validated against the
// relationship_types catalog; omitted, it resolves to the seeded "Next of
// Kin" row (see migration 000009).
func (r *Repo) CreateNextOfKin(ctx context.Context, claims auth.Claims, personID string, req models.NextOfKinRequest) (models.NextOfKinResult, error) {
	var result models.NextOfKinResult

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var relType models.RelationshipType
		if req.RelationshipTypeID != nil {
			if err := tx.Where("id = ? AND retired = false", *req.RelationshipTypeID).First(&relType).Error; err != nil {
				return fmt.Errorf("%w: %v", ErrUnknownRelationshipType, err)
			}
		} else if err := tx.Where("a_is_to_b = ?", "Next of Kin").First(&relType).Error; err != nil {
			return fmt.Errorf("%w: %v", ErrUnknownRelationshipType, err)
		}

		sex := enums.SexUnknown
		if req.Sex != nil {
			sex = *req.Sex
		}
		// Matches on given_name/family_name/primary_phone only — not sex,
		// unlike the patient case below, since a next-of-kin's sex is
		// rarely supplied (defaults to unknown) and shouldn't stop an
		// otherwise-exact name+phone match from deduping.
		kin, err := r.matchOrCreatePerson(tx, models.Person{
			Sex:          sex,
			GivenName:    req.GivenName,
			FamilyName:   req.FamilyName,
			PrimaryPhone: &req.PrimaryPhone,
			CreatedBy:    &claims.UserID,
		}, map[string]any{
			"given_name":    req.GivenName,
			"family_name":   req.FamilyName,
			"primary_phone": req.PrimaryPhone,
		})
		if err != nil {
			return err
		}

		rel := models.Relationship{
			PersonA:            personID,
			PersonB:            kin.ID,
			RelationshipTypeID: relType.ID,
			IsEmergencyContact: req.IsEmergencyContact,
			IsNextOfKin:        true,
			Voided:             false,
		}

		var existing models.Relationship
		err = tx.Where(
			"person_a = ? AND person_b = ? AND relationship_type_id = ? AND voided = false",
			rel.PersonA, rel.PersonB, rel.RelationshipTypeID,
		).First(&existing).Error
		switch {
		case err == nil:
			existing.IsEmergencyContact = rel.IsEmergencyContact
			existing.IsNextOfKin = rel.IsNextOfKin
			if err := tx.Save(&existing).Error; err != nil {
				return fmt.Errorf("update relationship: %w", err)
			}
			rel = existing
		case errors.Is(err, gorm.ErrRecordNotFound):
			if err := tx.Create(&rel).Error; err != nil {
				return fmt.Errorf("insert relationship: %w", err)
			}
		default:
			return fmt.Errorf("lookup relationship: %w", err)
		}

		result = models.NextOfKinResult{Person: kin, Relationship: rel}
		return nil
	})
	if err != nil {
		return models.NextOfKinResult{}, fmt.Errorf("persons: create next of kin: %w", err)
	}
	return result, nil
}

// UpdateRelationship applies only the fields req sets, then re-fetches the
// row — see models.UpdateRelationshipRequest's doc comment for why the
// kin's own name/phone go through PUT /persons/:id instead.
func (r *Repo) UpdateRelationship(ctx context.Context, id int64, req models.UpdateRelationshipRequest) (models.Relationship, error) {
	updates := map[string]any{}
	if req.IsEmergencyContact != nil {
		updates["is_emergency_contact"] = *req.IsEmergencyContact
	}
	if req.RelationshipTypeID != nil {
		var relType models.RelationshipType
		if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", *req.RelationshipTypeID).First(&relType).Error; err != nil {
			return models.Relationship{}, fmt.Errorf("%w: %v", ErrUnknownRelationshipType, err)
		}
		updates["relationship_type_id"] = relType.ID
	}

	var existing models.Relationship
	if len(updates) == 0 {
		if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&existing).Error; err != nil {
			return models.Relationship{}, ErrRelationshipNotFound
		}
		return existing, nil
	}

	result := r.db.WithContext(ctx).Model(&models.Relationship{}).
		Where("id = ? AND voided = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.Relationship{}, fmt.Errorf("persons: update relationship: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.Relationship{}, ErrRelationshipNotFound
	}
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&existing).Error; err != nil {
		return models.Relationship{}, fmt.Errorf("persons: update relationship: refetch: %w", err)
	}
	return existing, nil
}
