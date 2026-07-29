package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var personAddressSortColumns = map[string]string{
	"id": "id",
}

func (r *Repo) CreatePersonAddress(ctx context.Context, personID string, addr models.PersonAddress) (models.PersonAddress, error) {
	addr.PersonID = personID
	if addr.Country == "" {
		addr.Country = "Kenya"
	}
	if err := r.db.WithContext(ctx).Create(&addr).Error; err != nil {
		return models.PersonAddress{}, fmt.Errorf("persons: create address: %w", err)
	}
	return addr, nil
}

// UpdateAddress applies only the fields req sets, then re-fetches the row so
// the returned models.PersonAddress reflects the actual persisted state.
func (r *Repo) UpdateAddress(ctx context.Context, id int64, req models.UpdateAddressRequest) (models.PersonAddress, error) {
	updates := map[string]any{}
	if req.Preferred != nil {
		updates["preferred"] = *req.Preferred
	}
	if req.AddressLine1 != nil {
		updates["address_line_1"] = *req.AddressLine1
	}
	if req.AddressLine2 != nil {
		updates["address_line_2"] = *req.AddressLine2
	}
	if req.Village != nil {
		updates["village"] = *req.Village
	}
	if req.SubLocation != nil {
		updates["sub_location"] = *req.SubLocation
	}
	if req.Location != nil {
		updates["location"] = *req.Location
	}
	if req.Ward != nil {
		updates["ward"] = *req.Ward
	}
	if req.SubCounty != nil {
		updates["sub_county"] = *req.SubCounty
	}
	if req.County != nil {
		updates["county"] = *req.County
	}
	if req.City != nil {
		updates["city"] = *req.City
	}
	if req.PostalCode != nil {
		updates["postal_code"] = *req.PostalCode
	}
	if req.Country != nil {
		updates["country"] = *req.Country
	}
	if req.Latitude != nil {
		updates["latitude"] = *req.Latitude
	}
	if req.Longitude != nil {
		updates["longitude"] = *req.Longitude
	}

	var existing models.PersonAddress
	if len(updates) == 0 {
		if err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&existing).Error; err != nil {
			return models.PersonAddress{}, ErrAddressNotFound
		}
		return existing, nil
	}

	result := r.db.WithContext(ctx).Model(&models.PersonAddress{}).
		Where("id = ? AND voided = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.PersonAddress{}, fmt.Errorf("persons: update address: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.PersonAddress{}, ErrAddressNotFound
	}
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&existing).Error; err != nil {
		return models.PersonAddress{}, fmt.Errorf("persons: update address: refetch: %w", err)
	}
	return existing, nil
}

func (r *Repo) ListPersonAddresses(ctx context.Context, personID string, p listquery.Params) (listquery.Page[models.PersonAddress], error) {
	base := r.db.WithContext(ctx).Model(&models.PersonAddress{}).
		Where("person_id = ? AND voided = false", personID)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.PersonAddress]{}, fmt.Errorf("persons: list addresses: count: %w", err)
	}

	sortColumn := personAddressSortColumns[p.Sort]
	var addrs []models.PersonAddress
	err := base.Session(&gorm.Session{}).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&addrs).Error
	if err != nil {
		return listquery.Page[models.PersonAddress]{}, fmt.Errorf("persons: list addresses: %w", err)
	}
	return listquery.NewPage(addrs, total, p, models.PersonAddressSortOptions, nil), nil
}
