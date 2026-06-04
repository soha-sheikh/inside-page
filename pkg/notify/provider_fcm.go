package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// FCM push — legacy HTTP API (handy for quick prod) and HTTP v1 (service account).
//
// Legacy env: FCM_SERVER_KEY
// v1 env: FCM_PROJECT_ID + FCM_SERVICE_ACCOUNT_JSON (file path or inline JSON)
//
// Recipient: device token. Title from msg.Subject; body from msg.Body.
// Payload keys: fcm_title, fcm_image (optional overrides).
type FCMProvider struct {
	serverKey      string
	projectID      string
	serviceAccount []byte
	client         *http.Client
}

func FCMFromEnv() (*FCMProvider, bool) {
	key := envGet("FCM_SERVER_KEY")
	project := envGet("FCM_PROJECT_ID")
	sa := loadCredentialBytes("FCM_SERVICE_ACCOUNT_JSON")
	if key == "" && (project == "" || len(sa) == 0) {
		return nil, false
	}
	return &FCMProvider{
		serverKey:      key,
		projectID:      project,
		serviceAccount: sa,
		client:         vendorHTTPClient(),
	}, true
}

func (p *FCMProvider) Name() string { return "fcm" }

func (p *FCMProvider) Channel() Channel { return ChannelPush }

func (p *FCMProvider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	if p.serverKey != "" {
		return p.sendLegacy(ctx, msg)
	}
	return p.sendV1(ctx, msg)
}

func (p *FCMProvider) sendLegacy(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	title := msg.Subject
	if title == "" {
		title = "Notification"
	}
	body := map[string]any{
		"to": msg.Recipient,
		"notification": map[string]string{
			"title": title,
			"body":  msg.Body,
		},
		"data": payloadStringMap(msg.Payload),
	}
	status, resp, err := vendorPostJSON(ctx, p.client, "https://fcm.googleapis.com/fcm/send", map[string]string{
		"Authorization": "key=" + p.serverKey,
	}, body)
	if err != nil {
		return SendResult{}, err
	}
	if status < 200 || status >= 300 {
		return SendResult{}, vendorHTTPError(p.Name(), status, resp)
	}
	var out struct {
		Success      int    `json:"success"`
		MessageID    int64  `json:"message_id"`
		MulticastID  int64  `json:"multicast_id"`
		Results      []struct {
			MessageID string `json:"message_id"`
		} `json:"results"`
	}
	_ = json.Unmarshal(resp, &out)
	id := fmt.Sprintf("fcm-%d", out.MulticastID)
	if len(out.Results) > 0 && out.Results[0].MessageID != "" {
		id = out.Results[0].MessageID
	}
	return vendorAsyncResult(id), nil
}

func (p *FCMProvider) sendV1(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	token, err := googleAccessToken(ctx, p.serviceAccount, "https://www.googleapis.com/auth/firebase.messaging")
	if err != nil {
		return SendResult{}, fmt.Errorf("fcm: oauth: %w", err)
	}
	title := msg.Subject
	if title == "" {
		title = "Notification"
	}
	body := map[string]any{
		"message": map[string]any{
			"token": msg.Recipient,
			"notification": map[string]string{
				"title": title,
				"body":  msg.Body,
			},
			"data": payloadStringMap(msg.Payload),
		},
	}
	endpoint := fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", p.projectID)
	status, resp, err := vendorPostJSON(ctx, p.client, endpoint, map[string]string{
		"Authorization": "Bearer " + token,
	}, body)
	if err != nil {
		return SendResult{}, err
	}
	if status < 200 || status >= 300 {
		return SendResult{}, vendorHTTPError(p.Name(), status, resp)
	}
	var out struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(resp, &out)
	id := out.Name
	if id == "" {
		id = fmt.Sprintf("fcm-v1-%s", msg.ID)
	}
	return vendorAsyncResult(id), nil
}

func payloadStringMap(m map[string]any) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = fmt.Sprint(v)
	}
	return out
}

func loadCredentialBytes(envKey string) []byte {
	v := strings.TrimSpace(os.Getenv(envKey))
	if v == "" {
		return nil
	}
	if strings.HasPrefix(v, "{") {
		return []byte(v)
	}
	b, err := os.ReadFile(v)
	if err != nil {
		return nil
	}
	return b
}
