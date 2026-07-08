package repo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/extension/models"
)

func (r *Repo) ListExtensions(ctx context.Context, category string, enabledOnly bool) ([]models.Extension, error) {
	var exts []models.Extension
	q := r.db.WithContext(ctx).Where("voided = false")
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if enabledOnly {
		q = q.Where("is_enabled = true")
	}
	if err := q.Order("name asc").Find(&exts).Error; err != nil {
		return nil, err
	}
	return exts, nil
}

func (r *Repo) GetExtension(ctx context.Context, name string) (models.Extension, error) {
	var ext models.Extension
	if err := r.db.WithContext(ctx).Where("name = ? AND voided = false", name).First(&ext).Error; err != nil {
		return models.Extension{}, err
	}
	return ext, nil
}

func (r *Repo) CreateExtension(ctx context.Context, ext models.Extension) (models.Extension, error) {
	if ext.Config == nil {
		ext.Config = json.RawMessage(`{}`)
	}
	if ext.SubscribeEvents == nil {
		ext.SubscribeEvents = json.RawMessage(`[]`)
	}
	if err := r.db.WithContext(ctx).Create(&ext).Error; err != nil {
		return models.Extension{}, err
	}
	return ext, nil
}

func (r *Repo) UpdateExtensionConfig(ctx context.Context, name string, config json.RawMessage) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.Extension{}).
		Where("name = ? AND voided = false", name).
		Updates(map[string]any{"config": config, "last_updated_at": now}).Error
}

func (r *Repo) SetExtensionEnabled(ctx context.Context, name string, enabled bool) error {
	return r.db.WithContext(ctx).Model(&models.Extension{}).
		Where("name = ? AND voided = false", name).
		Update("is_enabled", enabled).Error
}

func (r *Repo) SetExtensionStatus(ctx context.Context, name string, status string) error {
	updates := map[string]any{"status": status}
	if status == "stopped" {
		now := time.Now()
		updates["stopped_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&models.Extension{}).
		Where("name = ? AND voided = false", name).
		Updates(updates).Error
}

func (r *Repo) UpdateExtensionVersion(ctx context.Context, name, version string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.Extension{}).
		Where("name = ? AND voided = false", name).
		Updates(map[string]any{"version": version, "last_updated_at": now}).Error
}

// RegisterIfAbsent creates the extension only when no non-voided record with
// the same name exists. Returns the existing or newly created record and a
// boolean indicating whether it was newly created.
func (r *Repo) RegisterIfAbsent(ctx context.Context, ext models.Extension) (models.Extension, bool, error) {
	var existing models.Extension
	err := r.db.WithContext(ctx).Where("name = ? AND voided = false", ext.Name).First(&existing).Error
	if err == nil {
		return existing, false, nil
	}
	if ext.Config == nil {
		ext.Config = json.RawMessage(`{}`)
	}
	if ext.SubscribeEvents == nil {
		ext.SubscribeEvents = json.RawMessage(`[]`)
	}
	if err := r.db.WithContext(ctx).Create(&ext).Error; err != nil {
		return models.Extension{}, false, err
	}
	return ext, true, nil
}

func (r *Repo) DeleteExtension(ctx context.Context, name string) error {
	return r.db.WithContext(ctx).Model(&models.Extension{}).
		Where("name = ? AND voided = false", name).
		Update("voided", true).Error
}
