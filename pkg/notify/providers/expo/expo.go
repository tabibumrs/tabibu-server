package expo

import (
	"context"
	"fmt"

	sdk "github.com/oliveroneill/exponent-server-sdk-golang/sdk"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/offline"
)

type sender struct {
	client *sdk.PushClient
}

var _ notify.PushSender = (*sender)(nil)

// New returns a PushSender. If q and mon are both non-nil the sender is wrapped
// in an offline queue that buffers push notifications to SQLite when connectivity is lost.
func New(q *offline.Queue, mon *netstatus.Monitor) notify.PushSender {
	s := &sender{client: sdk.NewPushClient(nil)}
	if q != nil && mon != nil {
		return offline.NewPushQueue(q, s, mon)
	}
	return s
}

func (s *sender) Send(ctx context.Context, msg notify.PushMessage) error {
	token, err := sdk.NewExponentPushToken(msg.Token)
	if err != nil {
		return fmt.Errorf("expo: invalid push token: %w", err)
	}

	data := make(map[string]string, len(msg.Data))
	for k, v := range msg.Data {
		if str, ok := v.(string); ok {
			data[k] = str
		}
	}

	pushMsg := &sdk.PushMessage{
		To:    []sdk.ExponentPushToken{token},
		Title: msg.Title,
		Body:  msg.Body,
		Data:  data,
	}

	resp, err := s.client.Publish(pushMsg)
	if err != nil {
		return fmt.Errorf("expo: publish: %w", err)
	}
	if err := resp.ValidateResponse(); err != nil {
		return fmt.Errorf("expo: invalid response: %w", err)
	}
	return nil
}
