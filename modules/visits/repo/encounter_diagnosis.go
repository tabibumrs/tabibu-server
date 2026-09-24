package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/enums"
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
	names, err := r.conceptNamesByID(ctx, ids)
	if err != nil {
		return nil, err
	}

	entries := make([]models.EncounterDiagnosisEntry, len(rows))
	for i, row := range rows {
		entries[i] = toDiagnosisEntry(row, names)
	}
	return entries, nil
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
	names, err := r.conceptNamesByID(ctx, ids)
	if err != nil {
		return models.EncounterDiagnosisEntry{}, err
	}
	return toDiagnosisEntry(row, names), nil
}

type conceptNameRow struct {
	ID   int
	UUID string
	Name string
}

// conceptNamesByID resolves {uuid, preferred name} for a batch of internal
// concept ids in one query — the same concept/concept_names join clinical's
// GetVitals uses, generalized to any caller (not obs-group-shaped).
func (r *Repo) conceptNamesByID(ctx context.Context, ids []int) (map[int]conceptNameRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []conceptNameRow
	err := r.db.WithContext(ctx).
		Table(`"concepts" AS c`).
		Select(`c.id, c.uuid, cn.name`).
		Joins(`JOIN "concept_names" cn ON cn.concept_id = c.id AND cn.locale_preferred = true AND cn.voided = false`).
		Where("c.id IN (?)", ids).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("visits: resolve concept names: %w", err)
	}
	byID := make(map[int]conceptNameRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	return byID, nil
}

func toDiagnosisEntry(d models.EncounterDiagnosis, names map[int]conceptNameRow) models.EncounterDiagnosisEntry {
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
		if row, ok := names[*d.DiagnosisConcept]; ok {
			entry.DiagnosisConceptUUID = &row.UUID
			entry.DiagnosisName = &row.Name
		}
	}
	return entry
}
