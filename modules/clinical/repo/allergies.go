package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
)

// RecordAllergy resolves any concept UUIDs given (allergen and/or reaction)
// to internal ids — set membership isn't enforced (see
// models.ConceptUUIDCommonDrugAllergensSet's doc comment): free text is
// always an accepted alternative, so the concept-set UUIDs only power a
// client-side suggestion list, never a validation gate here.
func (r *Repo) RecordAllergy(ctx context.Context, claims auth.Claims, patientID string, req models.RecordAllergyRequest) (models.AllergyEntry, error) {
	allergenConceptID, err := r.resolveOptionalConcept(ctx, req.AllergenConceptUUID)
	if err != nil {
		return models.AllergyEntry{}, err
	}
	reactionConceptID, err := r.resolveOptionalConcept(ctx, req.ReactionConceptUUID)
	if err != nil {
		return models.AllergyEntry{}, err
	}

	var onsetDate *time.Time
	if req.OnsetDate != nil && *req.OnsetDate != "" {
		t, err := time.Parse("2006-01-02", *req.OnsetDate)
		if err != nil {
			return models.AllergyEntry{}, fmt.Errorf("clinical: record allergy: parse onset_date: %w", err)
		}
		onsetDate = &t
	}

	allergy := models.PatientAllergy{
		PatientID:        patientID,
		EncounterID:      req.EncounterID,
		Category:         req.Category,
		AllergenConcept:  allergenConceptID,
		AllergenNonCoded: req.AllergenNonCoded,
		ReactionConcept:  reactionConceptID,
		ReactionNonCoded: req.ReactionNonCoded,
		Severity:         req.Severity,
		ClinicalStatus:   enums.ConditionStatusActive,
		OnsetDate:        onsetDate,
		Comment:          req.Comment,
		CreatedBy:        &claims.UserID,
	}
	if err := r.db.WithContext(ctx).Create(&allergy).Error; err != nil {
		return models.AllergyEntry{}, fmt.Errorf("clinical: record allergy: %w", err)
	}
	return r.GetAllergy(ctx, allergy.ID)
}

func (r *Repo) resolveOptionalConcept(ctx context.Context, uuid *string) (*int, error) {
	if uuid == nil || *uuid == "" {
		return nil, nil
	}
	id, err := r.concepts.GetConceptIDByUUID(ctx, *uuid)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrConceptNotFound, *uuid)
	}
	return &id, nil
}

// allergyConceptNames is one row of resolved allergen/reaction names,
// scanned straight off the join in allergyConceptNamesByID.
type allergyConceptNames struct {
	ID           int64
	AllergenUUID *string
	AllergenName *string
	ReactionUUID *string
	ReactionName *string
}

// allergyConceptNamesByID resolves the allergen/reaction concept name for
// every id given in one query — the same concept/concept_names join
// GetVitals uses for its obs children, but LEFT JOINed since allergen_concept
// and reaction_concept are both optional (vitals' concept_id never is).
func (r *Repo) allergyConceptNamesByID(ctx context.Context, ids []int64) (map[int64]allergyConceptNames, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []allergyConceptNames
	err := r.db.WithContext(ctx).
		Table(`"patient_allergies" AS pa`).
		Select(`pa.id, ac.uuid AS allergen_uuid, acn.name AS allergen_name, rc.uuid AS reaction_uuid, rcn.name AS reaction_name`).
		Joins(`LEFT JOIN "concepts" ac ON ac.id = pa.allergen_concept`).
		Joins(`LEFT JOIN "concept_names" acn ON acn.concept_id = ac.id AND acn.locale_preferred = true AND acn.voided = false`).
		Joins(`LEFT JOIN "concepts" rc ON rc.id = pa.reaction_concept`).
		Joins(`LEFT JOIN "concept_names" rcn ON rcn.concept_id = rc.id AND rcn.locale_preferred = true AND rcn.voided = false`).
		Where("pa.id IN (?)", ids).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("clinical: resolve allergy concept names: %w", err)
	}
	byID := make(map[int64]allergyConceptNames, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	return byID, nil
}

func toAllergyEntry(a models.PatientAllergy, names allergyConceptNames) models.AllergyEntry {
	return models.AllergyEntry{
		ID:                  a.ID,
		PatientID:           a.PatientID,
		EncounterID:         a.EncounterID,
		Category:            a.Category,
		AllergenConceptUUID: names.AllergenUUID,
		AllergenName:        names.AllergenName,
		AllergenNonCoded:    a.AllergenNonCoded,
		ReactionConceptUUID: names.ReactionUUID,
		ReactionName:        names.ReactionName,
		ReactionNonCoded:    a.ReactionNonCoded,
		Severity:            a.Severity,
		ClinicalStatus:      a.ClinicalStatus,
		OnsetDate:           a.OnsetDate,
		Comment:             a.Comment,
		CreatedAt:           a.CreatedAt,
		CreatedBy:           a.CreatedBy,
	}
}
