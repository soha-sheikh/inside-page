package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// WebhookProvider POSTs JSON to a single URL (custom gateway or vendor adapter).
type WebhookProvider struct {
	name    string
	channel Channel
	url     string
	secret  string
	client  *http.Client
}

func NewWebhookProvider(channel Channel, url, secret string) *WebhookProvider {
	return &WebhookProvider{
		name:    fmt.Sprintf("webhook-%s", channel),
		channel: channel,
		url:     url,
		secret:  secret,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *WebhookProvider) Name() string { return p.name }

func (p *WebhookProvider) Channel() Channel { return p.channel }

func (p *WebhookProvider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	body, err := json.Marshal(map[string]any{
		"message_id":  msg.ID,
		"tenant_slug": msg.TenantSlug,
		"channel":     string(msg.Channel),
		"recipient":   msg.Recipient,
		"subject":     msg.Subject,
		"body":        msg.Body,
		"payload":     msg.Payload,
		"attempt":     msg.Attempt,
	})
	if err != nil {
		return SendResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(body))
	if err != nil {
		return SendResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.secret != "" {
		mac := hmac.New(sha256.New, []byte(p.secret))
		mac.Write(body)
		req.Header.Set("X-IPD-Signature", hex.EncodeToString(mac.Sum(nil)))
	}
	res, err := p.client.Do(req)
	if err != nil {
		return SendResult{}, err
	}
	defer res.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return SendResult{}, fmt.Errorf("webhook status %d: %s", res.StatusCode, string(respBody))
	}
	var parsed struct {
		ProviderMessageID string `json:"provider_message_id"`
		Acknowledged      bool   `json:"acknowledged"`
	}
	if len(respBody) > 0 && json.Unmarshal(respBody, &parsed) == nil && parsed.ProviderMessageID != "" {
		return SendResult{
			ProviderMessageID: parsed.ProviderMessageID,
			Acknowledged:      parsed.Acknowledged,
		}, nil
	}
	return SendResult{
		ProviderMessageID: fmt.Sprintf("webhook-%s", uuid.NewString()),
		Acknowledged:      false,
	}, nil
}
