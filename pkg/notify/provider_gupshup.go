package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Gupshup SMS (https://docs.gupshup.io/docs/send-message-api).
//
// Env: GUPSHUP_USERID, GUPSHUP_PASSWORD, GUPSHUP_SOURCE (sender id / mask).
type GupshupProvider struct {
	userID   string
	password string
	source   string
	client   *http.Client
}

func GupshupFromEnv() (*GupshupProvider, bool) {
	if !envRequired("GUPSHUP_USERID", "GUPSHUP_PASSWORD") {
		return nil, false
	}
	return &GupshupProvider{
		userID:   envGet("GUPSHUP_USERID"),
		password: envGet("GUPSHUP_PASSWORD"),
		source:   envGet("GUPSHUP_SOURCE"),
		client:   vendorHTTPClient(),
	}, true
}

func (p *GupshupProvider) Name() string { return "gupshup" }

func (p *GupshupProvider) Channel() Channel { return ChannelSMS }

func (p *GupshupProvider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	q := url.Values{}
	q.Set("method", "SendMessage")
	q.Set("userid", p.userID)
	q.Set("password", p.password)
	q.Set("send_to", normalizePhone(msg.Recipient))
	q.Set("msg", msg.Body)
	q.Set("msg_type", "TEXT")
	q.Set("auth_scheme", "plain")
	q.Set("v", "1.1")
	q.Set("format", "json")
	if p.source != "" {
		q.Set("mask", p.source)
	}
	endpoint := "https://enterprise.smsgupshup.com/GatewayAPI/rest?" + q.Encode()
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
	var out struct {
		Response struct {
			ID string `json:"id"`
		} `json:"response"`
	}
	if json.Unmarshal(b, &out) == nil && out.Response.ID != "" {
		return vendorAsyncResult(out.Response.ID), nil
	}
	return vendorAsyncResult(fmt.Sprintf("gupshup-%s", msg.ID)), nil
}
