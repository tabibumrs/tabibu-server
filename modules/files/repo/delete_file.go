package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/files/models"
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	"gorm.io/gorm"
)

func (r *Repo) DeleteFile(ctx context.Context, id string) error {
	f, err := r.GetFile(ctx, id)
	if err != nil {
		return err
	}
	res, _ := registry.Lookup(f.ResourceTable)
	single := res.Kinds[f.Kind].Cardinality == registry.One
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.File{}).Where("id = ?", f.ID).
			Updates(map[string]any{"voided": true, "is_primary": false}).Error; err != nil {
			return err
		}
		if f.IsPrimary {
			var next models.File
			err := sameKind(tx, f.ResourceTable, f.ResourceID, f.Kind).
				Order("display_order ASC, created_at ASC").First(&next).Error
			if err == nil {
				if err := tx.Model(&models.File{}).Where("id = ?", next.ID).Update("is_primary", true).Error; err != nil {
					return err
				}
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		if single && res.OnSingleSet != nil {
			return res.OnSingleSet(ctx, tx, f.ResourceID, f.Kind, "")
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("files: delete: %w", err)
	}
	_ = r.store.Delete(ctx, f.ObjectKey)
	return nil
}
