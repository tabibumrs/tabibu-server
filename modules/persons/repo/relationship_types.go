package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

// ErrRelationshipTypeNotFound is returned by UpdateRelationshipType/
// RetireRelationshipType when the target row doesn't exist or is already
// retired.
var ErrRelationshipTypeNotFound = errors.New("persons: relationship type not found")

// ErrRelationshipTypeNameTaken is returned by CreateRelationshipType/
// UpdateRelationshipType when a_is_to_b would otherwise violate the DB's
// UNIQUE(relationship_types.a_is_to_b) constraint (migration 000009).
var ErrRelationshipTypeNameTaken = errors.New("persons: relationship type name already taken")

var relationshipTypeSortColumns = map[string]string{
	"a_is_to_b": "a_is_to_b",
}

func (r *Repo) listRelationshipTypesQuery(filters models.ListRelationshipTypesFilters) *gorm.DB {
	q := r.db.Model(&models.RelationshipType{})
	if !filters.IncludeRetired {
		q = q.Where("retired = false")
	}
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where("LOWER(a_is_to_b) LIKE ? OR LOWER(b_is_to_a) LIKE ? OR LOWER(description) LIKE ?", like, like, like)
	}
	return q
}

// ListRelationshipTypes backs GET /persons/relationship-types — a client
// app fetches this on startup to render the "relationship to patient"
// <select> when capturing next of kin.
func (r *Repo) ListRelationshipTypes(ctx context.Context, filters models.ListRelationshipTypesFilters, p listquery.Params) (listquery.Page[models.RelationshipType], error) {
	var total int64
	if err := r.listRelationshipTypesQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.RelationshipType]{}, fmt.Errorf("persons: list relationship types: count: %w", err)
	}

	sortColumn := relationshipTypeSortColumns[p.Sort]
	var types []models.RelationshipType
	err := r.listRelationshipTypesQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&types).Error
	if err != nil {
		return listquery.Page[models.RelationshipType]{}, fmt.Errorf("persons: list relationship types: %w", err)
	}
	return listquery.NewPage(types, total, p, models.ListRelationshipTypesSortOptions, models.ListRelationshipTypesFilterOptions), nil
}

func (r *Repo) GetRelationshipType(ctx context.Context, id int) (models.RelationshipType, error) {
	var rt models.RelationshipType
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&rt).Error; err != nil {
		return models.RelationshipType{}, fmt.Errorf("persons: get relationship type: %w", err)
	}
	return rt, nil
}

func (r *Repo) relationshipTypeNameExists(ctx context.Context, aIsToB string, excludeID int) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.RelationshipType{}).Where("a_is_to_b = ?", aIsToB)
	if excludeID != 0 {
		q = q.Where("id != ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, fmt.Errorf("persons: check relationship type name: %w", err)
	}
	return count > 0, nil
}

func (r *Repo) CreateRelationshipType(ctx context.Context, req models.CreateRelationshipTypeRequest) (models.RelationshipType, error) {
	taken, err := r.relationshipTypeNameExists(ctx, req.AIsToB, 0)
	if err != nil {
		return models.RelationshipType{}, err
	}
	if taken {
		return models.RelationshipType{}, ErrRelationshipTypeNameTaken
	}

	var desc *string
	if req.Description != "" {
		desc = &req.Description
	}
	rt := models.RelationshipType{AIsToB: req.AIsToB, BIsToA: req.BIsToA, Description: desc}
	if err := r.db.WithContext(ctx).Create(&rt).Error; err != nil {
		return models.RelationshipType{}, fmt.Errorf("persons: create relationship type: %w", err)
	}
	return rt, nil
}

func (r *Repo) UpdateRelationshipType(ctx context.Context, id int, req models.UpdateRelationshipTypeRequest) (models.RelationshipType, error) {
	if req.AIsToB != nil {
		taken, err := r.relationshipTypeNameExists(ctx, *req.AIsToB, id)
		if err != nil {
			return models.RelationshipType{}, err
		}
		if taken {
			return models.RelationshipType{}, ErrRelationshipTypeNameTaken
		}
	}

	updates := map[string]any{}
	if req.AIsToB != nil {
		updates["a_is_to_b"] = *req.AIsToB
	}
	if req.BIsToA != nil {
		updates["b_is_to_a"] = *req.BIsToA
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if len(updates) == 0 {
		return r.GetRelationshipType(ctx, id)
	}

	result := r.db.WithContext(ctx).Model(&models.RelationshipType{}).
		Where("id = ? AND retired = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.RelationshipType{}, fmt.Errorf("persons: update relationship type: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.RelationshipType{}, ErrRelationshipTypeNotFound
	}
	return r.GetRelationshipType(ctx, id)
}

// RetireRelationshipType soft-deletes a relationship type row. No
// retired_by/date_retired/reason columns exist on this table (unlike
// users/roles), so this is a plain flag flip — RowsAffected == 0 means the
// row either doesn't exist or was already retired, both surfacing as
// ErrRelationshipTypeNotFound rather than a generic success.
func (r *Repo) RetireRelationshipType(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Model(&models.RelationshipType{}).
		Where("id = ? AND retired = false", id).
		Update("retired", true)
	if result.Error != nil {
		return fmt.Errorf("persons: retire relationship type: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrRelationshipTypeNotFound
	}
	return nil
}
