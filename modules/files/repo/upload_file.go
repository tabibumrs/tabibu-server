package repo

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/tabibumrs/tabibu-server/modules/files/models"
	"github.com/tabibumrs/tabibu-server/modules/files/registry"
	"gorm.io/gorm"
)

func (r *Repo) UploadFile(ctx context.Context, in models.NewFile) (models.File, error) {
	f := models.File{
		ID:            uuid.NewString(),
		ResourceTable: in.ResourceTable,
		ResourceID:    in.ResourceID,
		Kind:          in.Kind,
		ContentType:   in.ContentType,
		SizeBytes:     int64(len(in.Data)),
		Width:         in.Width,
		Height:        in.Height,
		IsPrimary:     in.IsPrimary,
	}
	f.ObjectKey = fmt.Sprintf("files/%s/%s/%s.%s", in.ResourceTable, in.ResourceID, f.ID, in.Ext)
	if name := strings.TrimSpace(filepath.Base(in.FileName)); name != "" && name != "." {
		f.FileName = &name
	}
	if in.Caption != "" {
		c := in.Caption
		f.Caption = &c
	}
	if in.UploadedBy != "" {
		u := in.UploadedBy
		f.UploadedBy = &u
	}

	if err := r.store.Put(ctx, f.ObjectKey, bytes.NewReader(in.Data), int64(len(in.Data)), in.ContentType); err != nil {
		return models.File{}, fmt.Errorf("files: store put: %w", err)
	}

	res, _ := registry.Lookup(in.ResourceTable)
	var replaced []models.File
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		live := func() *gorm.DB { return sameKind(tx, f.ResourceTable, f.ResourceID, f.Kind) }
		if in.Single {
			if err := live().Find(&replaced).Error; err != nil {
				return err
			}
			if len(replaced) > 0 {
				if err := live().Updates(map[string]any{"voided": true, "is_primary": false}).Error; err != nil {
					return err
				}
			}
		}
		var count int64
		if err := live().Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			f.IsPrimary = true
		} else if f.IsPrimary {
			if err := live().Update("is_primary", false).Error; err != nil {
				return err
			}
		}
		f.DisplayOrder = int(count)
		if err := tx.Create(&f).Error; err != nil {
			return err
		}
		if in.Single && res.OnSingleSet != nil {
			return res.OnSingleSet(ctx, tx, f.ResourceID, f.Kind, registry.ContentURL(f.ID))
		}
		return nil
	})
	if err != nil {
		_ = r.store.Delete(ctx, f.ObjectKey)
		return models.File{}, fmt.Errorf("files: record upload: %w", err)
	}
	for _, old := range replaced {
		_ = r.store.Delete(ctx, old.ObjectKey)
	}
	fill(&f)
	return f, nil
}
