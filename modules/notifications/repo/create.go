package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/models"
)

func (r *Repo) CreateNotification(ctx context.Context, n models.Notification) (models.Notification, error) {
	n.ID = uuid.New().String()
	if err := r.db.ORM.WithContext(ctx).Create(&n).Error; err != nil {
		return models.Notification{}, fmt.Errorf("notifications: create: %w", err)
	}
	return n, nil
}

func (r *Repo) CreateTarget(ctx context.Context, t models.NotificationTarget) (models.NotificationTarget, error) {
	t.ID = uuid.New().String()
	if err := r.db.ORM.WithContext(ctx).Create(&t).Error; err != nil {
		return models.NotificationTarget{}, fmt.Errorf("notifications: create target: %w", err)
	}
	return t, nil
}

func (r *Repo) CreateDelivery(ctx context.Context, d models.NotificationDelivery) (models.NotificationDelivery, error) {
	d.ID = uuid.New().String()
	if d.Payload == nil {
		d.Payload = map[string]any{}
	}
	if err := r.db.ORM.WithContext(ctx).Create(&d).Error; err != nil {
		return models.NotificationDelivery{}, fmt.Errorf("notifications: create delivery: %w", err)
	}
	return d, nil
}
