package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var encounterTypeSortColumns = map[string]string{
	"name": "name",
}

func (r *Repo) listEncounterTypesQuery(filters models.ListEncounterTypesFilters) *gorm.DB {
	q := r.db.Model(&models.EncounterType{})
	if !filters.IncludeRetired {
		q = q.Where("retired = false")
	}
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", like, like)
	}
	return q
}

// ListEncounterTypes backs GET /encounters/types — a UI fetches this on
// startup to render the encounter-type <select> alongside GET /visits/types.
func (r *Repo) ListEncounterTypes(ctx context.Context, filters models.ListEncounterTypesFilters, p listquery.Params) (listquery.Page[models.EncounterType], error) {
	var total int64
	if err := r.listEncounterTypesQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.EncounterType]{}, fmt.Errorf("visits: list encounter types: count: %w", err)
	}

	sortColumn := encounterTypeSortColumns[p.Sort]
	var types []models.EncounterType
	err := r.listEncounterTypesQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&types).Error
	if err != nil {
		return listquery.Page[models.EncounterType]{}, fmt.Errorf("visits: list encounter types: %w", err)
	}
	return listquery.NewPage(types, total, p, models.ListEncounterTypesSortOptions, models.ListEncounterTypesFilterOptions), nil
}

func (r *Repo) GetEncounterType(ctx context.Context, id int) (models.EncounterType, error) {
	var et models.EncounterType
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&et).Error; err != nil {
		return models.EncounterType{}, fmt.Errorf("visits: get encounter type: %w", err)
	}
	return et, nil
}

func (r *Repo) encounterTypeNameExists(ctx context.Context, name string, excludeID int) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.EncounterType{}).Where("name = ?", name)
	if excludeID != 0 {
		q = q.Where("id != ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, fmt.Errorf("visits: check encounter type name: %w", err)
	}
	return count > 0, nil
}

// CreateEncounterType lets a hospital declare a new encounter type (e.g.
// "Doctor Consultation", "Discharge") — CreateEncounter already resolves
// encounter_type_id against this catalog, so a newly-created type is
// immediately usable with no other backend change.
func (r *Repo) CreateEncounterType(ctx context.Context, name, description string) (models.EncounterType, error) {
	taken, err := r.encounterTypeNameExists(ctx, name, 0)
	if err != nil {
		return models.EncounterType{}, err
	}
	if taken {
		return models.EncounterType{}, ErrEncounterTypeNameTaken
	}

	var desc *string
	if description != "" {
		desc = &description
	}
	encType := models.EncounterType{Name: name, Description: desc}
	if err := r.db.WithContext(ctx).Create(&encType).Error; err != nil {
		return models.EncounterType{}, fmt.Errorf("visits: create encounter type: %w", err)
	}
	return encType, nil
}

func (r *Repo) UpdateEncounterType(ctx context.Context, id int, req models.UpdateEncounterTypeRequest) (models.EncounterType, error) {
	if req.Name != nil {
		taken, err := r.encounterTypeNameExists(ctx, *req.Name, id)
		if err != nil {
			return models.EncounterType{}, err
		}
		if taken {
			return models.EncounterType{}, ErrEncounterTypeNameTaken
		}
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if len(updates) == 0 {
		return r.GetEncounterType(ctx, id)
	}

	result := r.db.WithContext(ctx).Model(&models.EncounterType{}).
		Where("id = ? AND retired = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.EncounterType{}, fmt.Errorf("visits: update encounter type: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.EncounterType{}, ErrEncounterTypeNotFound
	}
	return r.GetEncounterType(ctx, id)
}

// RetireEncounterType soft-deletes an encounter type row. No retired_by/
// date_retired/reason columns exist on this table (unlike users/roles), so
// this is a plain flag flip — RowsAffected == 0 means the row either
// doesn't exist or was already retired, both surfacing as
// ErrEncounterTypeNotFound rather than a generic success.
func (r *Repo) RetireEncounterType(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Model(&models.EncounterType{}).
		Where("id = ? AND retired = false", id).
		Update("retired", true)
	if result.Error != nil {
		return fmt.Errorf("visits: retire encounter type: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrEncounterTypeNotFound
	}
	return nil
}
