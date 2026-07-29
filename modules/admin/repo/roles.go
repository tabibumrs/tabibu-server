package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// ErrRoleNotFound is returned by UpdateRole/RetireRole when the target row
// doesn't exist (or, for RetireRole, was already retired) — mirrors
// ErrUserNotFound/modules/patients/repo's ErrPatientNotFound.
var ErrRoleNotFound = errors.New("admin: role not found")

// ErrRoleNameTaken is returned by CreateRole/UpdateRole when the name would
// otherwise violate the DB's UNIQUE(roles.name) constraint — checked up
// front so callers get a clean 409 via errors.Is instead of a raw
// constraint-violation 500.
var ErrRoleNameTaken = errors.New("admin: role name already taken")

var RoleSortOptions = []listquery.SortOption{
	{Field: "name", Type: listquery.FieldTypeString, Label: "Role name"},
}

var roleSortColumns = map[string]string{
	"name": "name",
}

// UpdateRoleRequest carries a partial update — nil fields are left unchanged.
type UpdateRoleRequest struct {
	Name        *string
	RoleGroup   *string
	Description *string
}

// RoleNameExists checks for a collision against the DB's UNIQUE(roles.name)
// constraint before insert/update. Deliberately unfiltered by retired,
// matching the (also unfiltered) DB constraint.
func (r *Repo) RoleNameExists(ctx context.Context, name string, excludeRoleID int) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.Role{}).Where("name = ?", name)
	if excludeRoleID != 0 {
		q = q.Where("id != ?", excludeRoleID)
	}
	var count int64
	err := q.Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("admin: check role name: %w", err)
	}
	return count > 0, nil
}

func (r *Repo) CreateRole(ctx context.Context, name, group, description string) (models.Role, error) {
	taken, err := r.RoleNameExists(ctx, name, 0)
	if err != nil {
		return models.Role{}, err
	}
	if taken {
		return models.Role{}, ErrRoleNameTaken
	}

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
	if err := r.db.WithContext(ctx).Model(&models.Role{}).Where("retired = false").Count(&total).Error; err != nil {
		return listquery.Page[models.Role]{}, fmt.Errorf("admin: list roles: count: %w", err)
	}

	sortColumn := roleSortColumns[p.Sort]
	var roles []models.Role
	err := r.db.WithContext(ctx).
		Where("retired = false").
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
	if err := r.db.WithContext(ctx).Where("id = ? AND retired = false", id).First(&role).Error; err != nil {
		return models.Role{}, fmt.Errorf("admin: get role: %w", err)
	}
	return role, nil
}

// UpdateRole applies only the fields req sets, then re-fetches the row so
// the returned models.Role reflects the actual persisted state.
func (r *Repo) UpdateRole(ctx context.Context, id int, req UpdateRoleRequest) (models.Role, error) {
	if req.Name != nil {
		taken, err := r.RoleNameExists(ctx, *req.Name, id)
		if err != nil {
			return models.Role{}, err
		}
		if taken {
			return models.Role{}, ErrRoleNameTaken
		}
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.RoleGroup != nil {
		updates["role_group"] = *req.RoleGroup
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if len(updates) == 0 {
		return r.GetRole(ctx, id)
	}

	result := r.db.WithContext(ctx).Model(&models.Role{}).
		Where("id = ? AND retired = false", id).
		Updates(updates)
	if result.Error != nil {
		return models.Role{}, fmt.Errorf("admin: update role: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return models.Role{}, ErrRoleNotFound
	}
	return r.GetRole(ctx, id)
}

// RetireRole soft-deletes a role row. RowsAffected == 0 means the row either
// doesn't exist or was already retired — both surface as ErrRoleNotFound
// rather than a generic success (mirrors RetireUser/VoidPatient).
func (r *Repo) RetireRole(ctx context.Context, id int, retiredBy, reason string) error {
	result := r.db.WithContext(ctx).Model(&models.Role{}).
		Where("id = ? AND retired = false", id).
		Updates(map[string]any{
			"retired": true, "retired_by": retiredBy, "date_retired": time.Now(), "retire_reason": reason,
		})
	if result.Error != nil {
		return fmt.Errorf("admin: retire role: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrRoleNotFound
	}
	return nil
}
