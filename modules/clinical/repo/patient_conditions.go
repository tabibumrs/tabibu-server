package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/clinical/models"
	conceptsmodels "github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// CreatePatientCondition resolves an optional concept UUID to an internal
// id — same coded-or-free-text duality as RecordAllergy/CreateEncounter
// Diagnosis, enforced by the handler (patient_conditions' own CHECK
// constraint).
func (r *Repo) CreatePatientCondition(ctx context.Context, claims auth.Claims, patientID string, req models.CreatePatientConditionRequest) (models.PatientConditionEntry, error) {
	conceptID, err := r.resolveOptionalConcept(ctx, req.ConditionConceptUUID)
	if err != nil {
		return models.PatientConditionEntry{}, err
	}
	categoryConceptID, err := r.resolveOptionalConcept(ctx, req.CategoryConceptUUID)
	if err != nil {
		return models.PatientConditionEntry{}, err
	}

	var onsetDate *time.Time
	if req.OnsetDate != nil && *req.OnsetDate != "" {
		t, err := time.Parse("2006-01-02", *req.OnsetDate)
		if err != nil {
			return models.PatientConditionEntry{}, fmt.Errorf("clinical: create patient condition: parse onset_date: %w", err)
		}
		onsetDate = &t
	}

	clinicalStatus := enums.ConditionStatusActive
	if req.ClinicalStatus != nil {
		clinicalStatus = *req.ClinicalStatus
	}
	laterality := enums.LateralityNotApplicable
	if req.Laterality != nil {
		laterality = *req.Laterality
	}

	condition := models.PatientCondition{
		PatientID:         patientID,
		EncounterID:       req.EncounterID,
		ConditionConcept:  conceptID,
		ConditionNonCoded: req.ConditionNonCoded,
		CategoryConcept:   categoryConceptID,
		CategoryNonCoded:  req.CategoryNonCoded,
		ClinicalStatus:    clinicalStatus,
		Laterality:        laterality,
		Severity:          req.Severity,
		OnsetDate:         onsetDate,
		AdditionalDetail:  req.AdditionalDetail,
		CreatedBy:         &claims.UserID,
	}
	if err := r.db.WithContext(ctx).Create(&condition).Error; err != nil {
		return models.PatientConditionEntry{}, fmt.Errorf("clinical: create patient condition: %w", err)
	}
	return r.getPatientConditionEntry(ctx, condition.ID)
}

var patientConditionSortColumns = map[string]string{
	"onset_date": "onset_date",
	"created_at": "created_at",
}

// ListPatientConditions lists one patient's own conditions, most-recent
// first — patient-scoped (not encounter-scoped, unlike visits' diagnoses),
// so this paginates the same way ListAllergies does rather than returning a
// bare slice.
func (r *Repo) ListPatientConditions(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.PatientConditionEntry], error) {
	base := r.db.WithContext(ctx).Model(&models.PatientCondition{}).
		Where("patient_id = ? AND voided = false", patientID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.PatientConditionEntry]{}, fmt.Errorf("clinical: list patient conditions: count: %w", err)
	}

	sortColumn := patientConditionSortColumns[p.Sort]
	var rows []models.PatientCondition
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&rows).Error
	if err != nil {
		return listquery.Page[models.PatientConditionEntry]{}, fmt.Errorf("clinical: list patient conditions: %w", err)
	}
	if len(rows) == 0 {
		return listquery.NewPage[models.PatientConditionEntry](nil, total, p, models.PatientConditionsSortOptions, nil), nil
	}

	ids := make([]int, 0, len(rows)*2)
	for _, row := range rows {
		if row.ConditionConcept != nil {
			ids = append(ids, *row.ConditionConcept)
		}
		if row.CategoryConcept != nil {
			ids = append(ids, *row.CategoryConcept)
		}
	}
	names, err := r.conceptNamesByID(ctx, ids)
	if err != nil {
		return listquery.Page[models.PatientConditionEntry]{}, err
	}

	entries := make([]models.PatientConditionEntry, len(rows))
	for i, row := range rows {
		entries[i] = toConditionEntry(row, names)
	}
	return listquery.NewPage(entries, total, p, models.PatientConditionsSortOptions, nil), nil
}

// UpdatePatientCondition applies only the fields req sets, then re-fetches
// the row with its concept name resolved. The condition/category/laterality
// are deliberately not editable here — see
// models.UpdatePatientConditionRequest's doc comment.
func (r *Repo) UpdatePatientCondition(ctx context.Context, id int64, req models.UpdatePatientConditionRequest) (models.PatientConditionEntry, error) {
	updates := map[string]any{}
	if req.ClinicalStatus != nil {
		updates["clinical_status"] = *req.ClinicalStatus
	}
	if req.EndDate != nil && *req.EndDate != "" {
		t, err := time.Parse("2006-01-02", *req.EndDate)
		if err != nil {
			return models.PatientConditionEntry{}, fmt.Errorf("clinical: update patient condition: parse end_date: %w", err)
		}
		updates["end_date"] = t
	}
	if req.AdditionalDetail != nil {
		updates["additional_detail"] = *req.AdditionalDetail
	}
	if len(updates) > 0 {
		result := r.db.WithContext(ctx).Model(&models.PatientCondition{}).
			Where("id = ? AND voided = false", id).
			Updates(updates)
		if result.Error != nil {
			return models.PatientConditionEntry{}, fmt.Errorf("clinical: update patient condition: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return models.PatientConditionEntry{}, ErrConditionNotFound
		}
	}
	return r.getPatientConditionEntry(ctx, id)
}

// VoidPatientCondition soft-deletes a condition row.
func (r *Repo) VoidPatientCondition(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Model(&models.PatientCondition{}).
		Where("id = ? AND voided = false", id).
		Update("voided", true)
	if result.Error != nil {
		return fmt.Errorf("clinical: void patient condition: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrConditionNotFound
	}
	return nil
}

func (r *Repo) getPatientConditionEntry(ctx context.Context, id int64) (models.PatientConditionEntry, error) {
	var row models.PatientCondition
	err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.PatientConditionEntry{}, ErrConditionNotFound
		}
		return models.PatientConditionEntry{}, fmt.Errorf("clinical: get patient condition: %w", err)
	}
	var ids []int
	if row.ConditionConcept != nil {
		ids = append(ids, *row.ConditionConcept)
	}
	if row.CategoryConcept != nil {
		ids = append(ids, *row.CategoryConcept)
	}
	names, err := r.conceptNamesByID(ctx, ids)
	if err != nil {
		return models.PatientConditionEntry{}, err
	}
	return toConditionEntry(row, names), nil
}

func toConditionEntry(c models.PatientCondition, names map[int]conceptsmodels.ConceptRef) models.PatientConditionEntry {
	entry := models.PatientConditionEntry{
		ID:                c.ID,
		PatientID:         c.PatientID,
		EncounterID:       c.EncounterID,
		ConditionNonCoded: c.ConditionNonCoded,
		CategoryNonCoded:  c.CategoryNonCoded,
		ClinicalStatus:    c.ClinicalStatus,
		Laterality:        c.Laterality,
		Severity:          c.Severity,
		OnsetDate:         c.OnsetDate,
		EndDate:           c.EndDate,
		AdditionalDetail:  c.AdditionalDetail,
		CreatedAt:         c.CreatedAt,
		CreatedBy:         c.CreatedBy,
	}
	if c.ConditionConcept != nil {
		if ref, ok := names[*c.ConditionConcept]; ok {
			entry.ConditionConceptUUID = &ref.UUID
			entry.ConditionName = &ref.Name
		}
	}
	if c.CategoryConcept != nil {
		if ref, ok := names[*c.CategoryConcept]; ok {
			entry.CategoryConceptUUID = &ref.UUID
			entry.CategoryName = &ref.Name
		}
	}
	return entry
}
