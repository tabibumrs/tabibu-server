package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var personAttributeSortColumns = map[string]string{
	"id": "id",
}

// CreatePersonAttribute resolves attributeTypeName against the seeded
// person_attribute_types catalog (e.g. "preferred_language") and stores
// value against personID. person_attributes has no audit columns.
func (r *Repo) CreatePersonAttribute(ctx context.Context, personID, attributeTypeName, value string) (models.PersonAttribute, error) {
	var attrType models.PersonAttributeType
	err := r.db.WithContext(ctx).Where("name = ? AND retired = false", attributeTypeName).First(&attrType).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.PersonAttribute{}, fmt.Errorf("%w: %q", ErrUnknownAttributeType, attributeTypeName)
		}
		return models.PersonAttribute{}, fmt.Errorf("persons: resolve attribute type: %w", err)
	}

	attr := models.PersonAttribute{
		PersonID:        personID,
		AttributeTypeID: attrType.ID,
		ValueReference:  value,
	}
	if err := r.db.WithContext(ctx).Create(&attr).Error; err != nil {
		return models.PersonAttribute{}, fmt.Errorf("persons: create attribute: %w", err)
	}
	return attr, nil
}

// UpdateAttribute applies only the fields req sets, then re-fetches the row.
func (r *Repo) UpdateAttribute(ctx context.Context, id int64, req models.UpdateAttributeRequest) (models.PersonAttribute, error) {
	var existing models.PersonAttribute
	if req.Value == nil {
		if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&existing).Error; err != nil {
			return models.PersonAttribute{}, ErrAttributeNotFound
		}
		return existing, nil
	}

	result := r.db.WithContext(ctx).Model(&models.PersonAttribute{}).
		Where("id = ? AND voided = false", id).
		Update("value_reference", *req.Value)
	if result.Error != nil {
		return models.PersonAttribute{}, fmt.Errorf("persons: update attribute: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.PersonAttribute{}, ErrAttributeNotFound
	}
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&existing).Error; err != nil {
		return models.PersonAttribute{}, fmt.Errorf("persons: update attribute: refetch: %w", err)
	}
	return existing, nil
}

func (r *Repo) ListPersonAttributes(ctx context.Context, personID string, p listquery.Params) (listquery.Page[models.PersonAttribute], error) {
	base := r.db.WithContext(ctx).Model(&models.PersonAttribute{}).
		Where("person_id = ? AND voided = false", personID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.PersonAttribute]{}, fmt.Errorf("persons: list attributes: count: %w", err)
	}

	sortColumn := personAttributeSortColumns[p.Sort]
	var attrs []models.PersonAttribute
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&attrs).Error
	if err != nil {
		return listquery.Page[models.PersonAttribute]{}, fmt.Errorf("persons: list attributes: %w", err)
	}
	return listquery.NewPage(attrs, total, p, models.PersonAttributeSortOptions, nil), nil
}
