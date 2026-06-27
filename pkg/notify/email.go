package notify

import "context"

type EmailMessage struct {
	To       []string
	CC       []string
	BCC      []string
	Subject  string
	HTMLBody string
	TextBody string
}

type EmailSender interface {
	Send(ctx context.Context, msg EmailMessage) error
}
