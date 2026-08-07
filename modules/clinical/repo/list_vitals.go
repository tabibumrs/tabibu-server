package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var vitalsSortColumns = map[string]string{
	"obs_datetime": "obs_datetime",
}

// listVitalsQuery is the parent obs-group rows for ListVitals — one row per
// recorded vitals-taking event, the same "obs_group_id IS NULL" parent-row
// convention GetVitals uses for a single encounter, generalized across
// whichever patient the filters narrow to.
func (r *Repo) listVitalsQuery(ctx context.Context, filters models.ListVitalsFilters) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&models.Obs{}).Where("obs_group_id IS NULL AND voided = false")
	if filters.PatientID != "" {
		q = q.Where("patient_id = ?", filters.PatientID)
	}
	return q
}

// ListVitals pages through obs-group parent rows (filtered per
// ListVitalsFilters), then batch-fetches every child row belonging to the
// current page's groups in one query — the same concept/concept_names join
// GetVitals uses — and assembles one PatientVitalsEntry per group.
func (r *Repo) ListVitals(ctx context.Context, filters models.ListVitalsFilters, p listquery.Params) (listquery.Page[models.PatientVitalsEntry], error) {
	base := r.listVitalsQuery(ctx, filters)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.PatientVitalsEntry]{}, fmt.Errorf("clinical: list vitals: count: %w", err)
	}

	sortColumn := vitalsSortColumns[p.Sort]
	var parents []models.Obs
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&parents).Error
	if err != nil {
		return listquery.Page[models.PatientVitalsEntry]{}, fmt.Errorf("clinical: list vitals: %w", err)
	}
	if len(parents) == 0 {
		return listquery.NewPage[models.PatientVitalsEntry](nil, total, p, models.VitalsSortOptions, models.ListVitalsFilterOptions), nil
	}

	parentIDs := make([]int64, len(parents))
	for i, parent := range parents {
		parentIDs[i] = parent.ID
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
		Where("o.obs_group_id IN (?) AND o.voided = false", parentIDs).
		Scan(&children).Error
	if err != nil {
		return listquery.Page[models.PatientVitalsEntry]{}, fmt.Errorf("clinical: list vitals: list children: %w", err)
	}

	vitalsByGroup := make(map[int64][]models.VitalObs, len(parents))
	for _, ch := range children {
		if ch.ObsGroupID == nil {
			continue
		}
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
		groupID := *ch.ObsGroupID
		vitalsByGroup[groupID] = append(vitalsByGroup[groupID], models.VitalObs{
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

	entries := make([]models.PatientVitalsEntry, len(parents))
	for i, parent := range parents {
		entries[i] = models.PatientVitalsEntry{
			ObsGroupID:  parent.ID,
			PatientID:   parent.PatientID,
			EncounterID: parent.EncounterID,
			ObsDatetime: parent.ObsDatetime,
			Comment:     parent.Comments,
			Vitals:      vitalsByGroup[parent.ID],
		}
	}

	return listquery.NewPage(entries, total, p, models.VitalsSortOptions, models.ListVitalsFilterOptions), nil
}
