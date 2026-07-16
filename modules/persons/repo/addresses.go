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
