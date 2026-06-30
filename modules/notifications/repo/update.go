package repo

import (
	"context"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/models"
)

func (r *Repo) UpdateDeliveryStatus(ctx context.Context, id string, update DeliveryStatusUpdate) error {
	updates := map[string]any{"status": update.Status}
	if update.SentAt != nil {
		updates["sent_at"] = update.SentAt
	}
	if update.DeliveredAt != nil {
		updates["delivered_at"] = update.DeliveredAt
	}
	if update.FailedAt != nil {
		updates["failed_at"] = update.FailedAt
	}
	if update.FailureReason != "" {
		updates["failure_reason"] = update.FailureReason
	}
	return r.db.ORM.WithContext(ctx).
		Model(&models.NotificationDelivery{}).
		Where("id = ?", id).
		Updates(updates).Error
}
