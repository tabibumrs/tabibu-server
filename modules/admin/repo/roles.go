package repo

import (
	"context"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
)

func (r *Repo) CreateRole(ctx context.Context, name, group, description string) (models.Role, error) {
	var desc *string
	if description != "" {
		desc = &description
	}
	role := models.Role{
		Name:        name,
		RoleGroup:   group,
		Description: desc,
	}
	if err := r.db.WithContext(ctx).Create(&role).Error; err != nil {
		return models.Role{}, fmt.Errorf("admin: create role: %w", err)
	}
	return role, nil
}

func (r *Repo) ListRoles(ctx context.Context) ([]models.Role, error) {
	var roles []models.Role
	if err := r.db.WithContext(ctx).Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("admin: list roles: %w", err)
	}
	return roles, nil
}

func (r *Repo) GetRole(ctx context.Context, id int) (models.Role, error) {
	var role models.Role
	if err := r.db.WithContext(ctx).First(&role, id).Error; err != nil {
		return models.Role{}, fmt.Errorf("admin: get role: %w", err)
	}
	return role, nil
}
