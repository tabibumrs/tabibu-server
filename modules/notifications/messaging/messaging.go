package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BryanMwangi/pine/logger"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/models"
	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/repo"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/broker"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
)

type Manager struct {
	repo  repo.Repository
	email notify.EmailSender
	sms   notify.SMSSender
	push  notify.PushSender
}

func New(r repo.Repository, email notify.EmailSender, sms notify.SMSSender, push notify.PushSender) *Manager {
	return &Manager{repo: r, email: email, sms: sms, push: push}
}

func (m *Manager) Subscribe(ctx context.Context, b broker.Broker) error {
	return b.Subscribe(ctx, TopicNotificationRequest, GroupNotificationHandler, m.onNotificationRequest)
}

func (m *Manager) onNotificationRequest(ctx context.Context, msg broker.Message) error {
	var req NotificationRequest
	if err := json.Unmarshal(msg.Payload, &req); err != nil {
		return fmt.Errorf("notifications: unmarshal request: %w", err)
	}
	return m.handle(ctx, req)
}

func (m *Manager) handle(ctx context.Context, req NotificationRequest) error {
	notif, err := m.repo.CreateNotification(ctx, models.Notification{
		NotificationType:   req.Type,
		Title:              req.Title,
		Body:               req.Body,
		Payload:            req.Payload,
		ImageURL:           req.ImageURL,
		TargetResourceID:   req.TargetResourceID,
		TargetResourceType: req.TargetResourceType,
	})
	if err != nil {
		return err
	}

	for _, r := range req.Recipients {
		target, err := m.repo.CreateTarget(ctx, models.NotificationTarget{
			NotificationID: notif.ID,
			PersonID:       r.PersonID,
		})
		if err != nil {
			logger.Error("notifications: create target: ", err.Error())
			continue
		}
		for _, ch := range req.Channels {
			m.dispatch(ctx, notif, target, r, ch)
		}
	}
	return nil
}

func (m *Manager) dispatch(ctx context.Context, notif models.Notification, target models.NotificationTarget, r Recipient, channel string) {
	now := time.Now().UTC()
	d := models.NotificationDelivery{
		NotificationTargetID: target.ID,
		Channel:              channel,
		Provider:             channel,
		Status:               "sent",
		SentAt:               &now,
	}

	switch channel {
	case "push":
		m.dispatchPush(ctx, notif, target, r.PersonID)
		return
	case "email":
		if r.Email == "" || m.email == nil {
			return
		}
		if err := m.email.Send(ctx, notify.EmailMessage{
			To:       []string{r.Email},
			Subject:  notif.Title,
			TextBody: notif.Body,
		}); err != nil {
			d.Status = "failed"
			d.SentAt = nil
			d.FailedAt = &now
			d.FailureReason = err.Error()
			logger.Error("notifications: email dispatch: ", err.Error())
		}
	case "sms":
		if r.Phone == "" || m.sms == nil {
			return
		}
		if err := m.sms.Send(ctx, notify.SMSMessage{
			Number: r.Phone,
			Body:   notif.Body,
		}); err != nil {
			d.Status = "failed"
			d.SentAt = nil
			d.FailedAt = &now
			d.FailureReason = err.Error()
			logger.Error("notifications: sms dispatch: ", err.Error())
		}
	default:
		return
	}

	if _, err := m.repo.CreateDelivery(ctx, d); err != nil {
		logger.Error("notifications: record delivery: ", err.Error())
	}
}

func (m *Manager) dispatchPush(ctx context.Context, notif models.Notification, target models.NotificationTarget, personID string) {
	tokens, err := m.repo.GetPushTokensByPersonID(ctx, personID)
	if err != nil || len(tokens) == 0 {
		return
	}
	for _, t := range tokens {
		now := time.Now().UTC()
		d := models.NotificationDelivery{
			NotificationTargetID: target.ID,
			Channel:              "push",
			Provider:             t.Provider,
			Status:               "sent",
			SentAt:               &now,
			Payload:              map[string]any{"token": t.PushToken, "device_id": t.DeviceID},
		}
		if err := m.push.Send(ctx, notify.PushMessage{
			Token: t.PushToken,
			Title: notif.Title,
			Body:  notif.Body,
		}); err != nil {
			d.Status = "failed"
			d.SentAt = nil
			d.FailedAt = &now
			d.FailureReason = err.Error()
			logger.Error("notifications: push dispatch: ", err.Error())
		}
		if _, err := m.repo.CreateDelivery(ctx, d); err != nil {
			logger.Error("notifications: record push delivery: ", err.Error())
		}
	}
}
