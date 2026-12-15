package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/files/models"
	"gorm.io/gorm"
)

func (r *Repo) UpdateFile(ctx context.Context, id string, req models.UpdateFileRequest) (models.File, error) {
	f, err := r.GetFile(ctx, id)
	if err != nil {
		return models.File{}, err
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{}
		if req.Caption != nil {
			updates["caption"] = *req.Caption
		}
		if req.FileName != nil {
			updates["file_name"] = *req.FileName
		}
		if req.DisplayOrder != nil {
			updates["display_order"] = *req.DisplayOrder
		}
		if req.IsPrimary != nil {
			if *req.IsPrimary {
				if err := sameKind(tx, f.ResourceTable, f.ResourceID, f.Kind).
					Where("id <> ?", f.ID).Update("is_primary", false).Error; err != nil {
					return err
				}
			}
			updates["is_primary"] = *req.IsPrimary
		}
		if len(updates) == 0 {
			return nil
		}
		return tx.Model(&models.File{}).Where("id = ?", f.ID).Updates(updates).Error
	})
	if err != nil {
		return models.File{}, fmt.Errorf("files: update: %w", err)
	}
	return r.GetFile(ctx, id)
}
