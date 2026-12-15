package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/tabibumrs/tabibu-server/modules/notifications/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
	"gorm.io/gorm"
)

func (r *Repo) inbox(ctx context.Context, personID string) *gorm.DB {
	return r.db.ORM.WithContext(ctx).
		Table("notification_targets t").
		Joins("JOIN notifications n ON n.id = t.notification_id").
		Where("t.person_id = ? AND t.voided = false AND n.voided = false", personID)
}

func (r *Repo) ListInbox(ctx context.Context, personID string, unreadOnly bool, notificationType string, p listquery.Params) (listquery.Page[models.InboxItem], error) {
	q := r.inbox(ctx, personID)
	if unreadOnly {
		q = q.Where("t.is_read = false")
	}
	if notificationType != "" {
		q = q.Where("n.notification_type = ?", notificationType)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return listquery.Page[models.InboxItem]{}, fmt.Errorf("notifications: list inbox: count: %w", err)
	}
	var rows []models.InboxItem
	err := q.Session(&gorm.Session{}).
		Select(`t.id, t.notification_id, n.notification_type, n.title, n.body, n.payload,
			n.image_url, n.target_resource_id, n.target_resource_type, t.is_read, t.read_at, t.created_at`).
		Order("t.created_at " + string(p.Order)).
		Limit(p.Limit()).Offset(p.Offset()).
		Scan(&rows).Error
	if err != nil {
		return listquery.Page[models.InboxItem]{}, fmt.Errorf("notifications: list inbox: %w", err)
	}
	return listquery.NewPage(rows, total, p, models.InboxSortOptions, models.InboxFilterOptions), nil
}

func (r *Repo) CountUnread(ctx context.Context, personID string) (int64, error) {
	var n int64
	if err := r.inbox(ctx, personID).Where("t.is_read = false").Count(&n).Error; err != nil {
		return 0, fmt.Errorf("notifications: count unread: %w", err)
	}
	return n, nil
}

func (r *Repo) MarkRead(ctx context.Context, personID, targetID string) (bool, error) {
	res := r.db.ORM.WithContext(ctx).Model(&models.NotificationTarget{}).
		Where("id = ? AND person_id = ? AND voided = false", targetID, personID).
		Updates(map[string]any{"is_read": true, "read_at": time.Now()})
	if res.Error != nil {
		return false, fmt.Errorf("notifications: mark read: %w", res.Error)
	}
	return res.RowsAffected > 0, nil
}

func (r *Repo) MarkAllRead(ctx context.Context, personID string) (int64, error) {
	res := r.db.ORM.WithContext(ctx).Model(&models.NotificationTarget{}).
		Where("person_id = ? AND is_read = false AND voided = false", personID).
		Updates(map[string]any{"is_read": true, "read_at": time.Now()})
	if res.Error != nil {
		return 0, fmt.Errorf("notifications: mark all read: %w", res.Error)
	}
	return res.RowsAffected, nil
}
