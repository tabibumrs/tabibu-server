package notify

import "context"

type PushMessage struct {
	Token string
	Title string
	Body  string
	Data  map[string]any
}

type PushSender interface {
	Send(ctx context.Context, msg PushMessage) error
}
