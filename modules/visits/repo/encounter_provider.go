package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
)

// AddEncounterProvider assigns a staff member to an encounter under a given
// role — validates both the encounter and the role exist first, so a bad
// id fails with a specific not-found error rather than a raw FK violation.
func (r *Repo) AddEncounterProvider(ctx context.Context, encounterID int64, req models.AddEncounterProviderRequest) (models.EncounterProviderEntry, error) {
	if _, err := r.GetEncounter(ctx, encounterID); err != nil {
		return models.EncounterProviderEntry{}, fmt.Errorf("visits: add encounter provider: %w", ErrEncounterNotFound)
	}
	var role models.EncounterRole
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", req.EncounterRoleID).First(&role).Error; err != nil {
		return models.EncounterProviderEntry{}, fmt.Errorf("visits: add encounter provider: %w", ErrEncounterRoleNotFound)
	}

	ep := models.EncounterProvider{
		EncounterID:     encounterID,
		StaffID:         req.StaffID,
		EncounterRoleID: req.EncounterRoleID,
	}
	if err := r.db.WithContext(ctx).Create(&ep).Error; err != nil {
		return models.EncounterProviderEntry{}, fmt.Errorf("visits: add encounter provider: %w", err)
	}
	return models.EncounterProviderEntry{
		ID: ep.ID, EncounterID: ep.EncounterID, StaffID: ep.StaffID,
		EncounterRoleID: ep.EncounterRoleID, RoleName: role.Name,
	}, nil
}

// ListEncounterProviders lists one encounter's assigned staff, role name
// resolved via a join on encounter_roles (owned by this same module — no
// cross-module call needed, unlike staff name resolution).
func (r *Repo) ListEncounterProviders(ctx context.Context, encounterID int64) ([]models.EncounterProviderEntry, error) {
	var rows []struct {
		models.EncounterProvider
		RoleName string
	}
	err := r.db.WithContext(ctx).
		Table(`"encounter_provider" AS ep`).
		Select(`ep.*, er.name AS role_name`).
		Joins(`JOIN "encounter_roles" er ON er.id = ep.encounter_role_id`).
		Where("ep.encounter_id = ? AND ep.voided = false", encounterID).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("visits: list encounter providers: %w", err)
	}
	entries := make([]models.EncounterProviderEntry, len(rows))
	for i, row := range rows {
		entries[i] = models.EncounterProviderEntry{
			ID: row.ID, EncounterID: row.EncounterID, StaffID: row.StaffID,
			EncounterRoleID: row.EncounterRoleID, RoleName: row.RoleName,
		}
	}
	return entries, nil
}

// RemoveEncounterProvider soft-deletes an encounter_provider row.
func (r *Repo) RemoveEncounterProvider(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Model(&models.EncounterProvider{}).
		Where("id = ? AND voided = false", id).
		Update("voided", true)
	if result.Error != nil {
		return fmt.Errorf("visits: remove encounter provider: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrEncounterProviderNotFound
	}
	return nil
}
