package repo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/tabibumrs/tabibu-server/db"
	"github.com/tabibumrs/tabibu-server/modules/notifications/models"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

// Repository is the single source of truth for all notification DB operations.
type Repository interface {
	CreateNotification(ctx context.Context, n models.Notification) (models.Notification, error)
	CreateTarget(ctx context.Context, t models.NotificationTarget) (models.NotificationTarget, error)
	CreateDelivery(ctx context.Context, d models.NotificationDelivery) (models.NotificationDelivery, error)
	UpdateDeliveryStatus(ctx context.Context, id string, update DeliveryStatusUpdate) error
	GetPushTokensByPersonID(ctx context.Context, personID string) ([]models.PushNotificationData, error)
	UpsertPushToken(ctx context.Context, data models.PushNotificationData) error
	GetEscalationCandidates(ctx context.Context, threshold time.Duration) ([]EscalationCandidate, error)

	// ListInbox is one person's notifications, newest first.
	ListInbox(ctx context.Context, personID string, unreadOnly bool, notificationType string, p listquery.Params) (listquery.Page[models.InboxItem], error)
	CountUnread(ctx context.Context, personID string) (int64, error)
	// MarkRead marks one of personID's own targets read; false when it
	// isn't theirs (or doesn't exist).
	MarkRead(ctx context.Context, personID, targetID string) (bool, error)
	MarkAllRead(ctx context.Context, personID string) (int64, error)
}

// EscalationCandidate is one unread notification target whose push/SMS delivery
// has exceeded the escalation threshold and has no existing email delivery.
// Payload is raw JSON because the serializer:json GORM tag does not apply to Raw scans.
type EscalationCandidate struct {
	TargetID  string          `gorm:"column:target_id"`
	PersonID  string          `gorm:"column:person_id"`
	Email     string          `gorm:"column:email"`
	Title     string          `gorm:"column:title"`
	Body      string          `gorm:"column:body"`
	Payload   json.RawMessage `gorm:"column:payload"`
	CreatedAt time.Time       `gorm:"column:created_at"`
}

// DeliveryStatusUpdate is a partial update applied when a delivery state changes
// (e.g. push receipt confirmed, email bounced). Only non-zero fields are written.
type DeliveryStatusUpdate struct {
	Status        string
	SentAt        *time.Time
	DeliveredAt   *time.Time
	FailedAt      *time.Time
	FailureReason string
}

// Repo is the concrete GORM implementation of Repository.
type Repo struct {
	db *db.DB
}

var _ Repository = (*Repo)(nil)

func New(database *db.DB) *Repo {
	return &Repo{db: database}
}
