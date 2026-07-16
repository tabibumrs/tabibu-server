package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
)

func (r *Repo) GetVisit(ctx context.Context, id int64) (models.Visit, error) {
	var v models.Visit
	err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&v).Error
	if err != nil {
		return models.Visit{}, fmt.Errorf("visits: get visit: %w", err)
	}
	return v, nil
}
