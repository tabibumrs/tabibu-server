package ses

import (
	"context"
	"fmt"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/netstatus"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/offline"
)

type sender struct {
	client *sesv2.Client
	from   string
}

var _ notify.EmailSender = (*sender)(nil)

// New returns an EmailSender backed by AWS SES. If accessKey and secretKey are
// both non-empty, static credentials are used; otherwise the default AWS chain
// applies. If q and mon are both non-nil the sender is wrapped in an offline queue.
func New(ctx context.Context, region, from, accessKey, secretKey string, q *offline.Queue, mon *netstatus.Monitor) (notify.EmailSender, error) {
	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(region),
	}
	if accessKey != "" && secretKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		))
	}

	cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("ses: load config: %w", err)
	}
	s := &sender{
		client: sesv2.NewFromConfig(cfg),
		from:   from,
	}
	if q != nil && mon != nil {
		return offline.NewEmailQueue(q, s, mon), nil
	}
	return s, nil
}

func (s *sender) Send(ctx context.Context, msg notify.EmailMessage) error {
	input := &sesv2.SendEmailInput{
		FromEmailAddress: &s.from,
		Destination: &types.Destination{
			ToAddresses:  msg.To,
			CcAddresses:  msg.CC,
			BccAddresses: msg.BCC,
		},
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{Data: &msg.Subject},
				Body:    &types.Body{},
			},
		},
	}

	if msg.HTMLBody != "" {
		input.Content.Simple.Body.Html = &types.Content{Data: &msg.HTMLBody}
	}
	if msg.TextBody != "" {
		input.Content.Simple.Body.Text = &types.Content{Data: &msg.TextBody}
	}

	if _, err := s.client.SendEmail(ctx, input); err != nil {
		return fmt.Errorf("ses: send: %w", err)
	}
	return nil
}
