package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	conceptsmodels "github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// RecordVitals validates every submitted observation against the current
// members of the Vital Signs concept set (see models.ConceptUUIDVitalSignsSet)
// — the only way a concept can be recorded here is if it's already a member
// of that set, which is pure data (concept_sets rows), not code. Adding a
// vital a hospital needs later is therefore a data change, never a redeploy.
//
// Two-phase obs-group insert: obs.obs_group_id FKs to obs.id itself, so the
// parent row must be inserted (and its generated id known) before any child
// row can reference it — schema-mandated, not a design choice.
func (r *Repo) RecordVitals(ctx context.Context, claims auth.Claims, encounterID int64, req models.RecordVitalsRequest) (models.VitalsResult, error) {
	enc, err := r.visits.GetEncounter(ctx, encounterID)
	if err != nil {
		return models.VitalsResult{}, fmt.Errorf("clinical: record vitals: %w", ErrEncounterNotFound)
	}

	setConceptID, err := r.concepts.GetConceptIDByUUID(ctx, models.ConceptUUIDVitalSignsSet)
	if err != nil {
		return models.VitalsResult{}, fmt.Errorf("clinical: record vitals: resolve vital signs set: %w", err)
	}
	// This is an internal membership check, not a client-facing page — pull the
	// whole set (capped at MaxPerPage) rather than the default page size, or a
	// set with more members than one default page would silently validate as
	// if the later ones didn't exist.
	membersPage, err := r.concepts.ListConceptSetMembers(ctx, models.ConceptUUIDVitalSignsSet,
		listquery.Params{Page: listquery.DefaultPage, PerPage: listquery.MaxPerPage, Sort: "sort_weight", Order: listquery.OrderAsc})
	if err != nil {
		return models.VitalsResult{}, fmt.Errorf("clinical: record vitals: list vital signs members: %w", err)
	}
	byUUID := make(map[string]conceptsmodels.ConceptSetMember, len(membersPage.Data))
	for _, m := range membersPage.Data {
		byUUID[m.UUID] = m
	}

	var result models.VitalsResult
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		parent := models.Obs{
			PatientID:   enc.PatientID,
			EncounterID: &encounterID,
			ConceptID:   setConceptID,
			Status:      enums.ObsStatusFinal,
			Comments:    req.Comment,
			CreatedBy:   &claims.UserID,
		}
		if err := tx.Create(&parent).Error; err != nil {
			return fmt.Errorf("insert obs-group parent: %w", err)
		}

		vitals := make([]models.VitalObs, 0, len(req.Observations))
		for _, entry := range req.Observations {
			member, ok := byUUID[entry.ConceptUUID]
			if !ok {
				return fmt.Errorf("%w: %s", ErrConceptNotInSet, entry.ConceptUUID)
			}
			if member.Datatype != "Numeric" {
				return fmt.Errorf("%w: %s is not numeric", ErrConceptNotInSet, entry.ConceptUUID)
			}
			conceptID, err := r.concepts.GetConceptIDByUUID(ctx, entry.ConceptUUID)
			if err != nil {
				return fmt.Errorf("%w: %s", ErrConceptNotFound, entry.ConceptUUID)
			}

			value := entry.Value
			interpretation, isCritical := interpret(value, member)
			refRange := referenceRange(member)

			child := models.Obs{
				PatientID:      enc.PatientID,
				EncounterID:    &encounterID,
				ConceptID:      conceptID,
				ObsGroupID:     &parent.ID,
				ValueNumeric:   &value,
				ValueUnits:     member.Units,
				ReferenceRange: refRange,
				Status:         enums.ObsStatusFinal,
				Interpretation: interpretation,
				IsCritical:     isCritical,
				Comments:       entry.Comment,
				CreatedBy:      &claims.UserID,
			}
			if err := tx.Create(&child).Error; err != nil {
				return fmt.Errorf("insert vital obs (%s): %w", entry.ConceptUUID, err)
			}

			var refRangeVal string
			if refRange != nil {
				refRangeVal = *refRange
			}
			var unitsVal string
			if member.Units != nil {
				unitsVal = *member.Units
			}
			vitals = append(vitals, models.VitalObs{
				ConceptUUID:    entry.ConceptUUID,
				Name:           member.Name,
				ValueNumeric:   value,
				Units:          unitsVal,
				ReferenceRange: refRangeVal,
				Interpretation: interpretationString(interpretation),
				IsCritical:     isCritical,
				Comment:        entry.Comment,
			})
		}

		result = models.VitalsResult{ObsGroupID: parent.ID, Comment: req.Comment, Vitals: vitals}
		return nil
	})
	if err != nil {
		return models.VitalsResult{}, fmt.Errorf("clinical: record vitals: %w", err)
	}
	return result, nil
}

// interpret compares value against member's numeric range, returning the
// interpretation to store and whether it's critical. nil/false if member
// has no range data (e.g. blood glucose in the sample has no normal range).
func interpret(value float64, member conceptsmodels.ConceptSetMember) (*enums.ObsInterpretation, bool) {
	if member.LowCritical != nil && value < *member.LowCritical {
		i := enums.ObsInterpretationCritical
		return &i, true
	}
	if member.HiCritical != nil && value > *member.HiCritical {
		i := enums.ObsInterpretationCritical
		return &i, true
	}
	if member.LowNormal != nil && value < *member.LowNormal {
		i := enums.ObsInterpretationLow
		return &i, false
	}
	if member.HiNormal != nil && value > *member.HiNormal {
		i := enums.ObsInterpretationHigh
		return &i, false
	}
	if member.LowNormal != nil || member.HiNormal != nil {
		i := enums.ObsInterpretationNormal
		return &i, false
	}
	return nil, false
}

// referenceRange renders a snapshot of the normal range in force at
// recording time, so the historical record stays meaningful even if the
// concept's ranges are edited later.
func referenceRange(member conceptsmodels.ConceptSetMember) *string {
	switch {
	case member.LowNormal != nil && member.HiNormal != nil:
		s := fmt.Sprintf("%g–%g", *member.LowNormal, *member.HiNormal)
		return &s
	case member.LowNormal != nil:
		s := fmt.Sprintf(">=%g", *member.LowNormal)
		return &s
	case member.HiNormal != nil:
		s := fmt.Sprintf("<=%g", *member.HiNormal)
		return &s
	default:
		return nil
	}
}

func interpretationString(i *enums.ObsInterpretation) *string {
	if i == nil {
		return nil
	}
	s := string(*i)
	return &s
}
