package twilio

import (
	"context"
	"fmt"

	twilioClient "github.com/twilio/twilio-go"
	twilioApi "github.com/twilio/twilio-go/rest/api/v2010"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/offline"
)

type sender struct {
	client *twilioClient.RestClient
	from   string
}

var _ notify.SMSSender = (*sender)(nil)

// New returns an SMSSender. If q and mon are both non-nil the sender is wrapped
// in an offline queue that buffers SMS messages to SQLite when connectivity is lost.
func New(accountSID, authToken, from string, q *offline.Queue, mon *netstatus.Monitor) notify.SMSSender {
	s := &sender{
		client: twilioClient.NewRestClientWithParams(twilioClient.ClientParams{
			Username: accountSID,
			Password: authToken,
		}),
		from: from,
	}
	if q != nil && mon != nil {
		return offline.NewSMSQueue(q, s, mon)
	}
	return s
}

func (s *sender) Send(_ context.Context, msg notify.SMSMessage) error {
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
