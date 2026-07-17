package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/modules/notifications/models"
	"github.com/tabibumrs/tabibu-server/modules/notifications/repo"
	"github.com/tabibumrs/tabibu-server/pkg/broker"
	"github.com/tabibumrs/tabibu-server/pkg/notify"
)

type Manager struct {
	repo     repo.Repository
	email    notify.EmailSender
	sms      notify.SMSSender
	push     notify.PushSender
	realtime notify.RealtimeSender
}

func New(r repo.Repository, email notify.EmailSender, sms notify.SMSSender, push notify.PushSender, realtime notify.RealtimeSender) *Manager {
	return &Manager{repo: r, email: email, sms: sms, push: push, realtime: realtime}
}

func (m *Manager) Subscribe(ctx context.Context, b broker.Broker) error {
	return broker.SubscribeWithRetry(ctx, b, TopicNotificationRequest, GroupNotificationHandler, m.onNotificationRequest)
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
		// Realtime replaces push, it does not supplement it — a user with the
		// app open should not also get a push notification for the same
		// event. See design.md §15 item 1.
		if m.realtime != nil && m.realtime.IsConnected(r.PersonID) {
			m.dispatchRealtime(ctx, notif, target, r.PersonID)
			return
		}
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

// dispatchRealtime delivers notif over the recipient's open WebSocket
// connection (see pkg/notify/realtime) instead of push. Unlike dispatchPush,
// this is a single delivery per recipient — the hub itself fans out to every
// device/tab that person has connected.
func (m *Manager) dispatchRealtime(ctx context.Context, notif models.Notification, target models.NotificationTarget, personID string) {
	now := time.Now().UTC()
	d := models.NotificationDelivery{
		NotificationTargetID: target.ID,
		Channel:              "realtime",
		Provider:             "realtime",
		Status:               "sent",
		SentAt:               &now,
	}
	if err := m.realtime.Send(ctx, personID, notify.RealtimeMessage{
		Title:  notif.Title,
		Body:   notif.Body,
		Action: mapAction(notif.Payload.Action),
	}); err != nil {
		d.Status = "failed"
		d.SentAt = nil
		d.FailedAt = &now
		d.FailureReason = err.Error()
		logger.Error("notifications: realtime dispatch: ", err.Error())
	}
	if _, err := m.repo.CreateDelivery(ctx, d); err != nil {
		logger.Error("notifications: record realtime delivery: ", err.Error())
	}
}

// mapAction converts the DB-persisted models.NotificationAction into its
// wire-format twin, notify.ActionPayload — same three fields, different
// named types (pkg/notify/realtime can't import modules/notifications, so
// there are necessarily two identically-shaped types; see pkg/notify/realtime.go).
func mapAction(a *models.NotificationAction) *notify.ActionPayload {
	if a == nil {
		return nil
	}
	return &notify.ActionPayload{
		ActionType: a.ActionType,
		Module:     a.Module,
		Params:     a.Params,
	}
}
