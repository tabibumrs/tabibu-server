package postal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Nexus-Labs-254/Tabibu-Server/pkg/notify"
)

type Sender struct {
	baseURL string
	apiKey  string
	from    string
	client  *http.Client
}

func New(baseURL, apiKey, from string) *Sender {
	return &Sender{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		from:    from,
		client:  &http.Client{},
	}
}

type sendRequest struct {
	To        []string `json:"to"`
	CC        []string `json:"cc,omitempty"`
	BCC       []string `json:"bcc,omitempty"`
	From      string   `json:"from"`
	Subject   string   `json:"subject"`
	HTMLBody  string   `json:"html_body,omitempty"`
	PlainBody string   `json:"plain_body,omitempty"`
}

type sendResponse struct {
	Status string `json:"status"`
	Data   struct {
		MessageID string `json:"message_id"`
	} `json:"data"`
}

func (s *Sender) Send(ctx context.Context, msg notify.EmailMessage) error {
	payload := sendRequest{
		To:        msg.To,
		CC:        msg.CC,
		BCC:       msg.BCC,
		From:      s.from,
		Subject:   msg.Subject,
		HTMLBody:  msg.HTMLBody,
		PlainBody: msg.TextBody,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("postal: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/api/v1/send/message", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("postal: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Server-API-Key", s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("postal: send: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("postal: unexpected status %d", resp.StatusCode)
	}

	var result sendResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("postal: decode response: %w", err)
	}
	if result.Status != "success" {
		return fmt.Errorf("postal: delivery failed with status %q", result.Status)
	}
	return nil
}
