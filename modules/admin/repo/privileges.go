package repo

import (
	"context"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
	"gorm.io/gorm/clause"
)

// GetRolePrivileges returns every privilege string granted to roleID.
// role_privileges rows are keyed by roles.privilege_id, not role_id directly —
// one privilege_id groups many privilege rows into the role's privilege set.
func (r *Repo) GetRolePrivileges(ctx context.Context, roleID int) ([]string, error) {
	var role models.Role
	if err := r.db.WithContext(ctx).Select("privilege_id").First(&role, roleID).Error; err != nil {
		return nil, fmt.Errorf("admin: get role privileges: %w", err)
	}

	var privileges []string
	err := r.db.WithContext(ctx).
		Model(&models.RolePrivilege{}).
		Where("id = ?", role.PrivilegeID).
		Pluck("privilege", &privileges).Error
	if err != nil {
		return nil, fmt.Errorf("admin: get role privileges: %w", err)
	}
	return privileges, nil
}

// GrantPrivilege adds a privilege string to roleID's privilege set. Takes
// effect immediately — every check is a live query, no cache to invalidate.
func (r *Repo) GrantPrivilege(ctx context.Context, roleID int, privilege string) error {
	var role models.Role
	if err := r.db.WithContext(ctx).Select("privilege_id").First(&role, roleID).Error; err != nil {
		return fmt.Errorf("admin: grant privilege: %w", err)
	}

	row := models.RolePrivilege{ID: role.PrivilegeID, Privilege: privilege}
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
	if err != nil {
		return fmt.Errorf("admin: grant privilege: %w", err)
	}
	return nil
}

func (r *Repo) RevokePrivilege(ctx context.Context, roleID int, privilege string) error {
	var role models.Role
	if err := r.db.WithContext(ctx).Select("privilege_id").First(&role, roleID).Error; err != nil {
		return fmt.Errorf("admin: revoke privilege: %w", err)
	}

	err := r.db.WithContext(ctx).
		Where("id = ? AND privilege = ?", role.PrivilegeID, privilege).
		Delete(&models.RolePrivilege{}).Error
	if err != nil {
		return fmt.Errorf("admin: revoke privilege: %w", err)
	}
	return nil
}
