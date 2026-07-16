package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// RoleSortOptions — roles has no voided/retired column at all (a small,
// fixed catalog referenced by users/role_privileges, confirmed against
// tabibu_schema.sql), so ListRoles gets pagination/sort only, no
// soft-delete filter to add.
var RoleSortOptions = []listquery.SortOption{
	{Field: "name", Label: "Role name"},
}

var roleSortColumns = map[string]string{
	"name": "name",
}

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

func (r *Repo) ListRoles(ctx context.Context, p listquery.Params) (listquery.Page[models.Role], error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.Role{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Role]{}, fmt.Errorf("admin: list roles: count: %w", err)
	}

	sortColumn := roleSortColumns[p.Sort]
	var roles []models.Role
	err := r.db.WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&roles).Error
	if err != nil {
		return listquery.Page[models.Role]{}, fmt.Errorf("admin: list roles: %w", err)
	}
	return listquery.NewPage(roles, total, p, RoleSortOptions, nil), nil
}

func (r *Repo) GetRole(ctx context.Context, id int) (models.Role, error) {
	var role models.Role
	if err := r.db.WithContext(ctx).First(&role, id).Error; err != nil {
		return models.Role{}, fmt.Errorf("admin: get role: %w", err)
	}
	return role, nil
}
