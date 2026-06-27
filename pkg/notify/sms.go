package notify

import "context"

type SMSMessage struct {
	Number string
	Body   string
}

type SMSSender interface {
	Send(ctx context.Context, msg SMSMessage) error
}
