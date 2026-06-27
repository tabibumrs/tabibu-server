package expo

import (
	"context"
	"fmt"

	sdk "github.com/oliveroneill/exponent-server-sdk-golang/sdk"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
)

type Sender struct {
	client *sdk.PushClient
}

func New() *Sender {
	return &Sender{
		client: sdk.NewPushClient(nil),
	}
}

func (s *Sender) Send(ctx context.Context, msg notify.PushMessage) error {
	token, err := sdk.NewExponentPushToken(msg.Token)
	if err != nil {
		return fmt.Errorf("expo: invalid push token: %w", err)
	}

	data := make(map[string]string, len(msg.Data))
	for k, v := range msg.Data {
		if s, ok := v.(string); ok {
			data[k] = s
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
