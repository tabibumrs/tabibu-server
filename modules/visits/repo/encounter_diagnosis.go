package repo

import (
	"context"
	"errors"
	"fmt"

	conceptsmodels "github.com/tabibumrs/tabibu-server/modules/concepts/models"
	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// CreateEncounterDiagnosis resolves an optional concept UUID to an internal
// id — same coded-or-free-text duality clinical's RecordAllergy enforces
// for patient_allergies, mirrored here for encounter_diagnosis' identical
// CHECK constraint (validated by the handler before this is ever called).
func (r *Repo) CreateEncounterDiagnosis(ctx context.Context, claims auth.Claims, encounterID int64, req models.CreateEncounterDiagnosisRequest) (models.EncounterDiagnosisEntry, error) {
	enc, err := r.GetEncounter(ctx, encounterID)
	if err != nil {
		return models.EncounterDiagnosisEntry{}, fmt.Errorf("visits: create encounter diagnosis: %w", ErrEncounterNotFound)
	}

	var conceptID *int
	if req.DiagnosisConceptUUID != nil && *req.DiagnosisConceptUUID != "" {
		id, err := r.concepts.GetConceptIDByUUID(ctx, *req.DiagnosisConceptUUID)
		if err != nil {
			return models.EncounterDiagnosisEntry{}, fmt.Errorf("%w: %s", ErrConceptNotFound, *req.DiagnosisConceptUUID)
		}
		conceptID = &id
	}

	certainty := req.Certainty
	if certainty == "" {
		certainty = enums.CertaintyProvisional
	}
	rank := req.Rank
	if rank == "" {
		rank = "primary"
	}

	diag := models.EncounterDiagnosis{
		EncounterID:       encounterID,
		PatientID:         enc.PatientID,
		DiagnosisConcept:  conceptID,
		DiagnosisNonCoded: req.DiagnosisNonCoded,
		Certainty:         certainty,
		Rank:              rank,
		Severity:          req.Severity,
		DiagnosedBy:       &claims.UserID,
	}
	if err := r.db.WithContext(ctx).Create(&diag).Error; err != nil {
		return models.EncounterDiagnosisEntry{}, fmt.Errorf("visits: create encounter diagnosis: %w", err)
	}
	return r.getEncounterDiagnosisEntry(ctx, diag.ID)
}

// ListEncounterDiagnoses lists one encounter's diagnoses, most-recent first.
func (r *Repo) ListEncounterDiagnoses(ctx context.Context, encounterID int64) ([]models.EncounterDiagnosisEntry, error) {
	var rows []models.EncounterDiagnosis
	err := r.db.WithContext(ctx).
		Where("encounter_id = ? AND voided = false", encounterID).
		Order("diagnosed_at DESC").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("visits: list encounter diagnoses: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}

	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		if row.DiagnosisConcept != nil {
			ids = append(ids, *row.DiagnosisConcept)
		}
	}
	names, err := r.diagnosisConceptNamesByID(ctx, ids)
	if err != nil {
		return nil, err
	}

	entries := make([]models.EncounterDiagnosisEntry, len(rows))
	for i, row := range rows {
		entries[i] = toDiagnosisEntry(row, names)
	}
	return entries, nil
}

var patientDiagnosisSortColumns = map[string]string{
	"diagnosed_at": "diagnosed_at",
}

// ListPatientDiagnoses lists one patient's own diagnoses across every
// encounter, most-recent first — patient-scoped (PatientID is already
// denormalized onto encounter_diagnosis, no join needed), so this
// paginates the same way clinical's ListPatientConditions does, unlike
// ListEncounterDiagnoses's bare-slice per-encounter shape above.
func (r *Repo) ListPatientDiagnoses(ctx context.Context, patientID string, p listquery.Params) (listquery.Page[models.EncounterDiagnosisEntry], error) {
	base := r.db.WithContext(ctx).Model(&models.EncounterDiagnosis{}).
		Where("patient_id = ? AND voided = false", patientID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.EncounterDiagnosisEntry]{}, fmt.Errorf("visits: list patient diagnoses: count: %w", err)
	}

	sortColumn := patientDiagnosisSortColumns[p.Sort]
	var rows []models.EncounterDiagnosis
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&rows).Error
	if err != nil {
		return listquery.Page[models.EncounterDiagnosisEntry]{}, fmt.Errorf("visits: list patient diagnoses: %w", err)
	}
	if len(rows) == 0 {
		return listquery.NewPage[models.EncounterDiagnosisEntry](nil, total, p, models.EncounterDiagnosesSortOptions, nil), nil
	}

	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		if row.DiagnosisConcept != nil {
			ids = append(ids, *row.DiagnosisConcept)
		}
	}
	names, err := r.diagnosisConceptNamesByID(ctx, ids)
	if err != nil {
		return listquery.Page[models.EncounterDiagnosisEntry]{}, err
	}

	entries := make([]models.EncounterDiagnosisEntry, len(rows))
	for i, row := range rows {
		entries[i] = toDiagnosisEntry(row, names)
	}
	return listquery.NewPage(entries, total, p, models.EncounterDiagnosesSortOptions, nil), nil
}

// UpdateEncounterDiagnosis applies only the fields req sets, then re-fetches
// the row with its concept name resolved. The condition/rank/severity are
// deliberately not editable here — see models.UpdateEncounterDiagnosisRequest's
// doc comment.
func (r *Repo) UpdateEncounterDiagnosis(ctx context.Context, id int64, req models.UpdateEncounterDiagnosisRequest) (models.EncounterDiagnosisEntry, error) {
	updates := map[string]any{}
	if req.Certainty != nil {
		updates["certainty"] = *req.Certainty
	}
	if len(updates) > 0 {
		result := r.db.WithContext(ctx).Model(&models.EncounterDiagnosis{}).
			Where("id = ? AND voided = false", id).
			Updates(updates)
		if result.Error != nil {
			return models.EncounterDiagnosisEntry{}, fmt.Errorf("visits: update encounter diagnosis: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return models.EncounterDiagnosisEntry{}, ErrDiagnosisNotFound
		}
	}
	return r.getEncounterDiagnosisEntry(ctx, id)
}

// VoidEncounterDiagnosis soft-deletes a diagnosis row.
func (r *Repo) VoidEncounterDiagnosis(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Model(&models.EncounterDiagnosis{}).
		Where("id = ? AND voided = false", id).
		Update("voided", true)
	if result.Error != nil {
		return fmt.Errorf("visits: void encounter diagnosis: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrDiagnosisNotFound
	}
	return nil
}

func (r *Repo) getEncounterDiagnosisEntry(ctx context.Context, id int64) (models.EncounterDiagnosisEntry, error) {
	var row models.EncounterDiagnosis
	err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.EncounterDiagnosisEntry{}, ErrDiagnosisNotFound
		}
		return models.EncounterDiagnosisEntry{}, fmt.Errorf("visits: get encounter diagnosis: %w", err)
	}
	var ids []int
	if row.DiagnosisConcept != nil {
		ids = []int{*row.DiagnosisConcept}
	}
	names, err := r.diagnosisConceptNamesByID(ctx, ids)
	if err != nil {
		return models.EncounterDiagnosisEntry{}, err
	}
	return toDiagnosisEntry(row, names), nil
}

// diagnosisConceptNamesByID resolves {uuid, preferred name} for a batch of
// internal concept ids via concepts.Service — visits doesn't own the
// concepts/concept_names tables, so this defers to the module that does
// (concepts.Repo.GetConceptsByIDs) instead of a raw join, same fix already
// applied to modules/clinical/repo/concept_external.go.
func (r *Repo) diagnosisConceptNamesByID(ctx context.Context, ids []int) (map[int]conceptsmodels.ConceptRef, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	refs, err := r.concepts.GetConceptsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("visits: resolve diagnosis concept names: %w", err)
	}
	byID := make(map[int]conceptsmodels.ConceptRef, len(refs))
	for _, ref := range refs {
		byID[ref.ID] = ref
	}
	return byID, nil
}

func toDiagnosisEntry(d models.EncounterDiagnosis, names map[int]conceptsmodels.ConceptRef) models.EncounterDiagnosisEntry {
	entry := models.EncounterDiagnosisEntry{
		ID:                d.ID,
		EncounterID:       d.EncounterID,
		PatientID:         d.PatientID,
		DiagnosisNonCoded: d.DiagnosisNonCoded,
		Certainty:         d.Certainty,
		Rank:              d.Rank,
		Severity:          d.Severity,
		DiagnosedBy:       d.DiagnosedBy,
		DiagnosedAt:       d.DiagnosedAt,
		CreatedAt:         d.CreatedAt,
	}
	if d.DiagnosisConcept != nil {
		if ref, ok := names[*d.DiagnosisConcept]; ok {
			entry.DiagnosisConceptUUID = &ref.UUID
			entry.DiagnosisName = &ref.Name
		}
	}
	return entry
}
