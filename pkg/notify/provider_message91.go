package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Message91 SMS (https://docs.msg91.com/).
//
// Env: MESSAGE91_AUTH_KEY, MESSAGE91_SENDER_ID.
// Optional: MESSAGE91_ROUTE (default 4), MESSAGE91_COUNTRY (default 91), MESSAGE91_TEMPLATE_ID (uses flow API when set).
type Message91Provider struct {
	authKey    string
	senderID   string
	route      string
	country    string
	templateID string
	client     *http.Client
}

func Message91FromEnv() (*Message91Provider, bool) {
	if !envRequired("MESSAGE91_AUTH_KEY") {
		return nil, false
	}
	route := envGet("MESSAGE91_ROUTE")
	if route == "" {
		route = "4"
	}
	country := envGet("MESSAGE91_COUNTRY")
	if country == "" {
		country = "91"
	}
	return &Message91Provider{
		authKey:    envGet("MESSAGE91_AUTH_KEY"),
		senderID:   envGet("MESSAGE91_SENDER_ID"),
		route:      route,
		country:    country,
		templateID: envGet("MESSAGE91_TEMPLATE_ID"),
		client:     vendorHTTPClient(),
	}, true
}

func (p *Message91Provider) Name() string { return "message91" }

func (p *Message91Provider) Channel() Channel { return ChannelSMS }

func (p *Message91Provider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	if p.templateID != "" {
		return p.sendFlow(ctx, msg)
	}
	return p.sendHTTP(ctx, msg)
}

func (p *Message91Provider) sendHTTP(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	q := url.Values{}
	q.Set("authkey", p.authKey)
	q.Set("mobiles", normalizePhone(msg.Recipient))
	q.Set("message", msg.Body)
	if p.senderID != "" {
		q.Set("sender", p.senderID)
	}
	q.Set("route", p.route)
	q.Set("country", p.country)
	endpoint := "https://control.msg91.com/api/sendhttp.php?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return SendResult{}, err
	}
	res, err := p.client.Do(req)
	if err != nil {
		return SendResult{}, err
	}
	defer res.Body.Close()
	b, _ := readLimited(res.Body, 64<<10)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return SendResult{}, vendorHTTPError(p.Name(), res.StatusCode, b)
	}
	id := strings.TrimSpace(string(b))
	if id == "" {
		id = fmt.Sprintf("message91-%s", msg.ID)
	}
	return vendorAsyncResult(id), nil
}

func (p *Message91Provider) sendFlow(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	body := map[string]any{
		"template_id": p.templateID,
		"short_url":   "0",
		"recipients": []map[string]string{{
			"mobiles": normalizePhone(msg.Recipient),
			"message": msg.Body,
		}},
	}
	status, resp, err := vendorPostJSON(ctx, p.client, "https://control.msg91.com/api/v5/flow/", map[string]string{
		"authkey": p.authKey,
	}, body)
	if err != nil {
		return SendResult{}, err
	}
	if status < 200 || status >= 300 {
		return SendResult{}, vendorHTTPError(p.Name(), status, resp)
	}
	var out struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	}
	_ = json.Unmarshal(resp, &out)
	id := out.Message
	if id == "" {
		id = fmt.Sprintf("message91-flow-%s", msg.ID)
	}
	return vendorAsyncResult(id), nil
}
