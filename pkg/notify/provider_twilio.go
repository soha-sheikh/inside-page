package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Twilio SMS (https://www.twilio.com/docs/sms/send-messages).
//
// Env: TWILIO_ACCOUNT_SID, TWILIO_AUTH_TOKEN, and TWILIO_FROM_NUMBER or TWILIO_MESSAGING_SERVICE_SID.
type TwilioProvider struct {
	accountSID string
	authToken  string
	from       string
	serviceSID string
	client     *http.Client
}

func TwilioFromEnv() (*TwilioProvider, bool) {
	if !envRequired("TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN") {
		return nil, false
	}
	from := envGet("TWILIO_FROM_NUMBER")
	svc := envGet("TWILIO_MESSAGING_SERVICE_SID")
	if from == "" && svc == "" {
		return nil, false
	}
	return &TwilioProvider{
		accountSID: envGet("TWILIO_ACCOUNT_SID"),
		authToken:  envGet("TWILIO_AUTH_TOKEN"),
		from:       from,
		serviceSID: svc,
		client:     vendorHTTPClient(),
	}, true
}

func (p *TwilioProvider) Name() string { return "twilio" }

func (p *TwilioProvider) Channel() Channel { return ChannelSMS }

func (p *TwilioProvider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	endpoint := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", p.accountSID)
	form := url.Values{}
	form.Set("To", normalizePhone(msg.Recipient))
	form.Set("Body", msg.Body)
	if p.serviceSID != "" {
		form.Set("MessagingServiceSid", p.serviceSID)
	} else {
		form.Set("From", p.from)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return SendResult{}, err
	}
	req.SetBasicAuth(p.accountSID, p.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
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
		SID string `json:"sid"`
	}
	if err := json.Unmarshal(b, &out); err != nil || out.SID == "" {
		return vendorAsyncResult("twilio-unknown"), nil
	}
	return vendorAsyncResult(out.SID), nil
}

func normalizePhone(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "")
	return s
}
