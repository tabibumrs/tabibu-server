package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
)

// GetVitals reads back a previously-recorded vitals-taking event: the
// parent obs-group row (for its overall comment) plus every child row
// sharing its obs_group_id.
func (r *Repo) GetVitals(ctx context.Context, encounterID int64) (models.VitalsResult, error) {
	var parent models.Obs
	err := r.db.WithContext(ctx).
		Where("encounter_id = ? AND obs_group_id IS NULL AND voided = false", encounterID).
		Order("obs_datetime DESC").
		First(&parent).Error
	if err != nil {
		return models.VitalsResult{}, fmt.Errorf("clinical: get vitals: %w", err)
	}

	var children []struct {
		models.Obs
		ConceptUUID string
		Name        string
	}
	err = r.db.WithContext(ctx).
		Table(`"obs" AS o`).
		Select(`o.*, c.uuid AS concept_uuid, cn.name AS name`).
		Joins(`JOIN "concepts" c ON c.id = o.concept_id`).
		Joins(`JOIN "concept_names" cn ON cn.concept_id = c.id AND cn.locale_preferred = true AND cn.voided = false`).
		Where("o.obs_group_id = ? AND o.voided = false", parent.ID).
		Scan(&children).Error
	if err != nil {
		return models.VitalsResult{}, fmt.Errorf("clinical: get vitals: list children: %w", err)
	}

	vitals := make([]models.VitalObs, 0, len(children))
	for _, ch := range children {
		var value float64
		if ch.ValueNumeric != nil {
			value = *ch.ValueNumeric
		}
		var units string
		if ch.ValueUnits != nil {
			units = *ch.ValueUnits
		}
		var refRange string
		if ch.ReferenceRange != nil {
			refRange = *ch.ReferenceRange
		}
		var interpretation *string
		if ch.Interpretation != nil {
			s := string(*ch.Interpretation)
			interpretation = &s
		}
		vitals = append(vitals, models.VitalObs{
			ConceptUUID:    ch.ConceptUUID,
			Name:           ch.Name,
			ValueNumeric:   value,
			Units:          units,
			ReferenceRange: refRange,
			Interpretation: interpretation,
			IsCritical:     ch.IsCritical,
			Comment:        ch.Comments,
		})
	}

	return models.VitalsResult{ObsGroupID: parent.ID, Comment: parent.Comments, Vitals: vitals}, nil
}
