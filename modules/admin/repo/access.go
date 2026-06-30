package repo

import (
	"context"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/admin/models"
	"gorm.io/gorm/clause"
)

func (r *Repo) IsResourceRestricted(ctx context.Context, table, id string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.RestrictedResource{}).
		Where("resource_table = ? AND resource_id = ?", table, id).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("admin: is resource restricted: %w", err)
	}
	return count > 0, nil
}

func (r *Repo) HasResourceGrant(ctx context.Context, table, id, userID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ResourceAccessGrant{}).
		Where("resource_table = ? AND resource_id = ? AND user_id = ?", table, id, userID).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("admin: has resource grant: %w", err)
	}
	return count > 0, nil
}

func (r *Repo) RestrictResource(ctx context.Context, table, id, restrictedBy string) error {
	row := models.RestrictedResource{ResourceTable: table, ResourceID: id, RestrictedBy: restrictedBy}
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
	if err != nil {
		return fmt.Errorf("admin: restrict resource: %w", err)
	}
	return nil
}

func (r *Repo) UnrestrictResource(ctx context.Context, table, id string) error {
	err := r.db.WithContext(ctx).
		Where("resource_table = ? AND resource_id = ?", table, id).
		Delete(&models.RestrictedResource{}).Error
	if err != nil {
		return fmt.Errorf("admin: unrestrict resource: %w", err)
	}
	return nil
}

func (r *Repo) GrantResourceAccess(ctx context.Context, table, id, userID, grantedBy string) error {
	row := models.ResourceAccessGrant{ResourceTable: table, ResourceID: id, UserID: userID, GrantedBy: grantedBy}
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error
	if err != nil {
		return fmt.Errorf("admin: grant resource access: %w", err)
	}
	return nil
}

func (r *Repo) RevokeResourceAccess(ctx context.Context, table, id, userID string) error {
	err := r.db.WithContext(ctx).
		Where("resource_table = ? AND resource_id = ? AND user_id = ?", table, id, userID).
		Delete(&models.ResourceAccessGrant{}).Error
	if err != nil {
		return fmt.Errorf("admin: revoke resource access: %w", err)
	}
	return nil
}
