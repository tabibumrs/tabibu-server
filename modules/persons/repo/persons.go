package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/pkg/auth"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var personSortColumns = map[string]string{
	"created_at": "created_at",
}

func (r *Repo) CreatePerson(ctx context.Context, claims auth.Claims, p models.Person) (models.Person, error) {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	p.CreatedBy = &claims.UserID
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return models.Person{}, fmt.Errorf("persons: create: %w", err)
	}
	return p, nil
}

func (r *Repo) GetPerson(ctx context.Context, id string) (models.Person, error) {
	var p models.Person
	err := r.db.WithContext(ctx).
		Where("id = ? AND voided = false", id).
		First(&p).Error
	if err != nil {
		return models.Person{}, fmt.Errorf("persons: get: %w", err)
	}
	return p, nil
}

func (r *Repo) listPersonsQuery(filters models.ListFilters) *gorm.DB {
	q := r.db.Where("voided = false")
	if filters.Query != "" {
		like := "%" + strings.ToLower(filters.Query) + "%"
		q = q.Where(
			"LOWER(given_name) LIKE ? OR LOWER(family_name) LIKE ? OR LOWER(email) LIKE ? OR primary_phone LIKE ?",
			like, like, like, "%"+filters.Query+"%",
		)
	}
	return q
}

func (r *Repo) ListPersons(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Person], error) {
	var total int64
	if err := r.listPersonsQuery(filters).WithContext(ctx).Model(&models.Person{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Person]{}, fmt.Errorf("persons: list: count: %w", err)
	}

	sortColumn := personSortColumns[p.Sort]
	var persons []models.Person
	err := r.listPersonsQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&persons).Error
	if err != nil {
		return listquery.Page[models.Person]{}, fmt.Errorf("persons: list: %w", err)
	}
	return listquery.NewPage(persons, total, p, models.ListSortOptions, models.ListFilterOptions), nil
}
