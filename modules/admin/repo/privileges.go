package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/admin/models"
	"gorm.io/gorm/clause"
)

// ListRolePrivileges returns every privilege string granted to roleID.
func (r *Repo) ListRolePrivileges(ctx context.Context, roleID int) ([]string, error) {
	var privileges []string
	err := r.db.WithContext(ctx).
		Model(&models.RolePrivilege{}).
		Where("role_id = ?", roleID).
		Pluck("privilege", &privileges).Error
	if err != nil {
		return nil, fmt.Errorf("admin: get role privileges: %w", err)
	}
	return privileges, nil
}

func (r *Repo) HasRolePrivilege(ctx context.Context, roleID int, priv string) (bool, error) {
	var exists bool
	err := r.db.WithContext(ctx).
		Raw(`
			SELECT EXISTS (
				SELECT 1
				FROM role_privileges
				WHERE role_id = ? AND privilege = ?
			)
		`, roleID, priv).
		Scan(&exists).Error
	if err != nil {
		return false, fmt.Errorf("admin: check role privilege: %w", err)
	}
	return exists, nil
}

func (r *Repo) GrantPrivileges(ctx context.Context, roleID int, privileges []string) error {
	if len(privileges) == 0 {
		return nil
	}
	rows := make([]models.RolePrivilege, len(privileges))
	for i, p := range privileges {
		rows[i] = models.RolePrivilege{RoleID: roleID, Privilege: p}
	}
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&rows).Error
	if err != nil {
		return fmt.Errorf("admin: grant privileges: %w", err)
	}
	return nil
}

func (r *Repo) RevokePrivileges(ctx context.Context, roleID int, privileges []string) error {
	if len(privileges) == 0 {
		return nil
	}
	err := r.db.WithContext(ctx).
		Where("role_id = ? AND privilege IN ?", roleID, privileges).
		Delete(&models.RolePrivilege{}).Error
	if err != nil {
		return fmt.Errorf("admin: revoke privileges: %w", err)
	}
	return nil
}

// ListAllPrivileges returns every distinct privilege string currently granted
// to any role. Useful for discovering what privileges are in use.
func (r *Repo) ListAllPrivileges(ctx context.Context) ([]string, error) {
	var privs []string
	err := r.db.WithContext(ctx).
		Model(&models.RolePrivilege{}).
		Distinct("privilege").
		Order("privilege").
		Pluck("privilege", &privs).Error
	if err != nil {
		return nil, fmt.Errorf("admin: list all privileges: %w", err)
	}
	return privs, nil
}
