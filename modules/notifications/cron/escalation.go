package cron

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	htmltemplate "html/template"
	texttemplate "text/template"
	"time"

	pinecron "github.com/BryanMwangi/pine/cron"
	"github.com/BryanMwangi/pine/logger"
	"github.com/tabibumrs/tabibu-server/modules/notifications/models"
	"github.com/tabibumrs/tabibu-server/modules/notifications/repo"
	"github.com/tabibumrs/tabibu-server/pkg/notify"
	"github.com/tabibumrs/tabibu-server/templates"
)

type escalationItem struct {
	Title  string
	Body   string
	Action *models.NotificationAction
	SentAt time.Time
}

type escalationEmailData struct {
	Notifications []escalationItem
}

type escalationService struct {
	repo      repo.Repository
	email     notify.EmailSender
	threshold time.Duration
}

func (s *escalationService) run() error {
	if s.email == nil {
		return nil
	}
	ctx := context.Background()
	candidates, err := s.repo.GetEscalationCandidates(ctx, s.threshold)
	if err != nil {
		return err
	}
	logger.Info(fmt.Sprintf("notifications: escalation: found %d candidates", len(candidates)))
	if len(candidates) == 0 {
		return nil
	}

	byEmail := make(map[string][]repo.EscalationCandidate)
	for _, c := range candidates {
		byEmail[c.Email] = append(byEmail[c.Email], c)
	}

	for email, group := range byEmail {
		if err := s.escalate(ctx, email, group); err != nil {
			logger.Error("notifications: escalation: ", err.Error())
		}
	}
	return nil
}

func (s *escalationService) escalate(ctx context.Context, email string, group []repo.EscalationCandidate) error {
	items := make([]escalationItem, 0, len(group))
	for _, c := range group {
		var payload models.NotificationPayload
		// Malformed payload just means no action link in the escalation email;
		// the notification's title/body still come through, so this isn't fatal.
		_ = json.Unmarshal(c.Payload, &payload)
		items = append(items, escalationItem{
			Title:  c.Title,
			Body:   c.Body,
			Action: payload.Action,
			SentAt: c.CreatedAt,
		})
	}

	data := escalationEmailData{Notifications: items}
	htmlBody, textBody, err := renderEscalationTemplates(data)
	if err != nil {
		return fmt.Errorf("notifications: escalation: render: %w", err)
	}

	subject := fmt.Sprintf("You have %d unread notification", len(items))
	if len(items) > 1 {
		subject += "s"
	}

	now := time.Now().UTC()
	sendErr := s.email.Send(ctx, notify.EmailMessage{
		To:       []string{email},
		Subject:  subject,
		HTMLBody: htmlBody,
		TextBody: textBody,
	})

	for _, c := range group {
		d := models.NotificationDelivery{
			NotificationTargetID: c.TargetID,
			Channel:              "email",
			Provider:             "escalation",
		}
		if sendErr != nil {
			d.Status = "failed"
			d.FailedAt = &now
			d.FailureReason = sendErr.Error()
		} else {
			d.Status = "sent"
			d.SentAt = &now
		}
		if _, err := s.repo.CreateDelivery(ctx, d); err != nil {
			logger.Error("notifications: escalation: record delivery: ", err.Error())
		}
	}

	return sendErr
}

func renderEscalationTemplates(data escalationEmailData) (htmlBody, textBody string, err error) {
	htmlTmpl, err := htmltemplate.ParseFS(templates.FS, "notifications/escalation.html")
	if err != nil {
		return "", "", fmt.Errorf("parse html template: %w", err)
	}
	var htmlBuf bytes.Buffer
	if err := htmlTmpl.Execute(&htmlBuf, data); err != nil {
		return "", "", fmt.Errorf("execute html template: %w", err)
	}

	txtTmpl, err := texttemplate.ParseFS(templates.FS, "notifications/escalation.txt")
	if err != nil {
		return "", "", fmt.Errorf("parse text template: %w", err)
	}
	var txtBuf bytes.Buffer
	if err := txtTmpl.Execute(&txtBuf, data); err != nil {
		return "", "", fmt.Errorf("execute text template: %w", err)
	}

	return htmlBuf.String(), txtBuf.String(), nil
}

// EscalationJob returns a Pine cron Job that escalates unread push/SMS notifications
// to email after threshold has passed. The job runs every interval.
func (m *Manager) EscalationJob(threshold, interval time.Duration) pinecron.Job {
	svc := &escalationService{
		repo:      m.repo,
		email:     m.email,
		threshold: threshold,
	}
	if m.email == nil {
		return pinecron.Job{
			Fn:   func() error { return nil },
			Time: interval,
		}
	}
	return pinecron.Job{
		Fn:   svc.run,
		Time: interval,
	}
}
