package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/files/models"
	"gorm.io/gorm"
)

func (r *Repo) GetFile(ctx context.Context, id string) (models.File, error) {
	var f models.File
	err := r.db.WithContext(ctx).Where("id = ? AND NOT voided", id).First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.File{}, ErrFileNotFound
	}
	if err != nil {
		return models.File{}, fmt.Errorf("files: get: %w", err)
	}
	fill(&f)
	return f, nil
}
