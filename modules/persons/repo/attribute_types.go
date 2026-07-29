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

// ErrAttributeTypeNameTaken is returned by CreateAttributeType/
// UpdateAttributeType when name would otherwise violate the DB's
// UNIQUE(person_attribute_types.name) constraint — checked up front so
// callers get a clean 409 via errors.Is instead of a raw
// constraint-violation 500.
var ErrAttributeTypeNameTaken = errors.New("persons: attribute type name already taken")

// ErrAttributeTypeNotFound is returned by UpdateAttributeType/
// RetireAttributeType when the target row doesn't exist or is already
// retired.
var ErrAttributeTypeNotFound = errors.New("persons: attribute type not found")

var personAttributeTypeSortColumns = map[string]string{
	"sort_weight": "sort_weight",
	"name":        "name",
}

func (r *Repo) listAttributeTypesQuery(filters models.ListAttributeTypesFilters) *gorm.DB {
	q := r.db.Model(&models.PersonAttributeType{})
	if !filters.IncludeRetired {
		q = q.Where("retired = false")
	}
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", like, like)
	}
	return q
}

// ListAttributeTypes backs the "what can be captured" discovery call a UI
// makes before rendering a dynamic registration form.
func (r *Repo) ListAttributeTypes(ctx context.Context, filters models.ListAttributeTypesFilters, p listquery.Params) (listquery.Page[models.PersonAttributeType], error) {
	var total int64
	if err := r.listAttributeTypesQuery(filters).WithContext(ctx).Count(&total).Error; err != nil {
		return listquery.Page[models.PersonAttributeType]{}, fmt.Errorf("persons: list attribute types: count: %w", err)
	}

	sortColumn := personAttributeTypeSortColumns[p.Sort]
	var types []models.PersonAttributeType
	err := r.listAttributeTypesQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&types).Error
	if err != nil {
		return listquery.Page[models.PersonAttributeType]{}, fmt.Errorf("persons: list attribute types: %w", err)
	}
	return listquery.NewPage(types, total, p, models.ListAttributeTypesSortOptions, models.ListAttributeTypesFilterOptions), nil
}

func (r *Repo) GetAttributeType(ctx context.Context, id int) (models.PersonAttributeType, error) {
	var at models.PersonAttributeType
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&at).Error; err != nil {
		return models.PersonAttributeType{}, fmt.Errorf("persons: get attribute type: %w", err)
	}
	return at, nil
}

func (r *Repo) attributeTypeNameExists(ctx context.Context, name string, excludeID int) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.PersonAttributeType{}).Where("name = ?", name)
	if excludeID != 0 {
		q = q.Where("id != ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, fmt.Errorf("persons: check attribute type name: %w", err)
	}
	return count > 0, nil
}

// CreateAttributeType lets a hospital declare a new capturable person
// attribute (e.g. "occupation") — CreatePersonAttribute already resolves
// any name in this catalog dynamically, so this needs no other backend
// change to take effect.
func (r *Repo) CreateAttributeType(ctx context.Context, req models.CreateAttributeTypeRequest) (models.PersonAttributeType, error) {
	taken, err := r.attributeTypeNameExists(ctx, req.Name, 0)
	if err != nil {
		return models.PersonAttributeType{}, err
	}
	if taken {
		return models.PersonAttributeType{}, ErrAttributeTypeNameTaken
	}

	var desc *string
	if req.Description != "" {
		desc = &req.Description
	}
	attrType := models.PersonAttributeType{
		Name:        req.Name,
		Description: desc,
		Datatype:    req.Datatype,
		SortWeight:  req.SortWeight,
	}
	if err := r.db.WithContext(ctx).Create(&attrType).Error; err != nil {
		return models.PersonAttributeType{}, fmt.Errorf("persons: create attribute type: %w", err)
	}
	return attrType, nil
}

func (r *Repo) UpdateAttributeType(ctx context.Context, id int, req models.UpdateAttributeTypeRequest) (models.PersonAttributeType, error) {
	if req.Name != nil {
		taken, err := r.attributeTypeNameExists(ctx, *req.Name, id)
		if err != nil {
			return models.PersonAttributeType{}, err
		}
		if taken {
			return models.PersonAttributeType{}, ErrAttributeTypeNameTaken
		}
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Datatype != nil {
		updates["datatype"] = *req.Datatype
	}
	if req.SortWeight != nil {
		updates["sort_weight"] = *req.SortWeight
	}
	if len(updates) == 0 {
		return r.GetAttributeType(ctx, id)
	}

	result := r.db.WithContext(ctx).Model(&models.PersonAttributeType{}).
		Where("id = ? AND retired = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.PersonAttributeType{}, fmt.Errorf("persons: update attribute type: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.PersonAttributeType{}, ErrAttributeTypeNotFound
	}
	return r.GetAttributeType(ctx, id)
}

// RetireAttributeType soft-deletes an attribute type row. No retired_by/
// date_retired/reason columns exist on this table (unlike users/roles), so
// this is a plain flag flip — RowsAffected == 0 means the row either
// doesn't exist or was already retired, both surfacing as
// ErrAttributeTypeNotFound rather than a generic success.
func (r *Repo) RetireAttributeType(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Model(&models.PersonAttributeType{}).
		Where("id = ? AND retired = false", id).
		Update("retired", true)
	if result.Error != nil {
		return fmt.Errorf("persons: retire attribute type: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrAttributeTypeNotFound
	}
	return nil
}
