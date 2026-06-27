package twilio

import (
	"context"
	"fmt"

	twilioClient "github.com/twilio/twilio-go"
	twilioApi "github.com/twilio/twilio-go/rest/api/v2010"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
)

type Sender struct {
	client *twilioClient.RestClient
	from   string
}

func New(accountSID, authToken, from string) *Sender {
	client := twilioClient.NewRestClientWithParams(twilioClient.ClientParams{
		Username: accountSID,
		Password: authToken,
	})
	return &Sender{client: client, from: from}
}

func (s *Sender) Send(_ context.Context, msg notify.SMSMessage) error {
	params := &twilioApi.CreateMessageParams{}
	params.SetTo(msg.Number)
	params.SetFrom(s.from)
	params.SetBody(msg.Body)

	_, err := s.client.Api.CreateMessage(params)
	if err != nil {
		return fmt.Errorf("twilio: send to %s: %w", msg.Number, err)
	}
	return nil
}
