package repo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/extensions/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

var extensionSortColumns = map[string]string{
	"name": "name",
}

func (r *Repo) listExtensionsQuery(filters models.ListFilters) *gorm.DB {
	q := r.db.Where("voided = false")
	if filters.Category != "" {
		q = q.Where("category = ?", filters.Category)
	}
	if filters.EnabledOnly {
		q = q.Where("is_enabled = true")
	}
	return q
}

func (r *Repo) ListExtensions(ctx context.Context, filters models.ListFilters, p listquery.Params) (listquery.Page[models.Extension], error) {
	var total int64
	if err := r.listExtensionsQuery(filters).WithContext(ctx).Model(&models.Extension{}).Count(&total).Error; err != nil {
		return listquery.Page[models.Extension]{}, err
	}

	sortColumn := extensionSortColumns[p.Sort]
	var exts []models.Extension
	err := r.listExtensionsQuery(filters).WithContext(ctx).
		Order(sortColumn + " " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Find(&exts).Error
	if err != nil {
		return listquery.Page[models.Extension]{}, err
	}
	return listquery.NewPage(exts, total, p, models.ListSortOptions, models.ListFilterOptions), nil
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
