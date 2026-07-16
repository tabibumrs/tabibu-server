package repo

import (
	"context"
	"fmt"

	"github.com/tabibumrs/tabibu-server/modules/visits/models"
)

func (r *Repo) GetEncounter(ctx context.Context, id int64) (models.Encounter, error) {
	var e models.Encounter
	err := r.db.WithContext(ctx).Where("id = ? AND voided = false", id).First(&e).Error
	if err != nil {
		return models.Encounter{}, fmt.Errorf("visits: get encounter: %w", err)
	}
	return e, nil
}
