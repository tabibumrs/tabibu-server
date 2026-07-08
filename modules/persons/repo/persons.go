package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/persons/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/auth"
	"github.com/google/uuid"
)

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

func (r *Repo) ListPersons(ctx context.Context, query string) ([]models.Person, error) {
	q := r.db.WithContext(ctx).Where("voided = false")
	if query != "" {
		like := "%" + strings.ToLower(query) + "%"
		q = q.Where(
			"LOWER(given_name) LIKE ? OR LOWER(family_name) LIKE ? OR LOWER(email) LIKE ? OR primary_phone LIKE ?",
			like, like, like, "%"+query+"%",
		)
	}
	var persons []models.Person
	if err := q.Find(&persons).Error; err != nil {
		return nil, fmt.Errorf("persons: list: %w", err)
	}
	return persons, nil
}
