package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// SendGrid email (https://docs.sendgrid.com/api-reference/mail-send/mail-send).
//
// Env: SENDGRID_API_KEY, SENDGRID_FROM_EMAIL, SENDGRID_FROM_NAME (optional).
type SendGridProvider struct {
	apiKey    string
	fromEmail string
	fromName  string
	client    *http.Client
}

func SendGridFromEnv() (*SendGridProvider, bool) {
	if !envRequired("SENDGRID_API_KEY", "SENDGRID_FROM_EMAIL") {
		return nil, false
	}
	return &SendGridProvider{
		apiKey:    envGet("SENDGRID_API_KEY"),
		fromEmail: envGet("SENDGRID_FROM_EMAIL"),
		fromName:  envGet("SENDGRID_FROM_NAME"),
		client:    vendorHTTPClient(),
	}, true
}

func (p *SendGridProvider) Name() string { return "sendgrid" }

func (p *SendGridProvider) Channel() Channel { return ChannelEmail }

func (p *SendGridProvider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	from := map[string]string{"email": p.fromEmail}
	if p.fromName != "" {
		from["name"] = p.fromName
	}
	body := map[string]any{
		"personalizations": []map[string]any{{
			"to": []map[string]string{{"email": msg.Recipient}},
		}},
		"from": from,
		"subject": msg.Subject,
		"content": []map[string]string{{
			"type":  "text/plain",
			"value": msg.Body,
		}},
	}
	if msg.Subject == "" {
		body["subject"] = "Notification"
	}
	status, resp, err := vendorPostJSON(ctx, p.client, "https://api.sendgrid.com/v3/mail/send", map[string]string{
		"Authorization": "Bearer " + p.apiKey,
	}, body)
	if err != nil {
		return SendResult{}, err
	}
	if status < 200 || status >= 300 {
		return SendResult{}, vendorHTTPError(p.Name(), status, resp)
	}
	// SendGrid returns 202 with empty body; use message id header surrogate.
	id := fmt.Sprintf("sendgrid-%s", msg.ID)
	var errBody struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	_ = json.Unmarshal(resp, &errBody)
	return vendorAsyncResult(id), nil
}
