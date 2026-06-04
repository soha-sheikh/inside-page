package notify

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// APNS push (https://developer.apple.com/documentation/usernotifications).
//
// Env: APNS_KEY_ID, APNS_TEAM_ID, APNS_TOPIC (bundle id), APNS_KEY_P8 (path or PEM),
// APNS_PRODUCTION=true|false (default false = sandbox).
//
// Recipient: device token. Subject = notification title; body = alert body.
type APNSProvider struct {
	keyID      string
	teamID     string
	topic      string
	key        *ecdsa.PrivateKey
	production bool
	client     *http.Client
	tokenMu    sync.Mutex
	cachedJWT  string
	jwtExpiry  time.Time
}

func APNSFromEnv() (*APNSProvider, bool) {
	if !envRequired("APNS_KEY_ID", "APNS_TEAM_ID", "APNS_TOPIC", "APNS_KEY_P8") {
		return nil, false
	}
	pemBytes := loadCredentialBytes("APNS_KEY_P8")
	if len(pemBytes) == 0 {
		return nil, false
	}
	key, err := parseAPNSPrivateKey(pemBytes)
	if err != nil {
		return nil, false
	}
	prod := strings.EqualFold(envGet("APNS_PRODUCTION"), "true") || envGet("APNS_PRODUCTION") == "1"
	return &APNSProvider{
		keyID:      envGet("APNS_KEY_ID"),
		teamID:     envGet("APNS_TEAM_ID"),
		topic:      envGet("APNS_TOPIC"),
		key:        key,
		production: prod,
		client:     vendorHTTPClient(),
	}, true
}

func (p *APNSProvider) Name() string { return "apns" }

func (p *APNSProvider) Channel() Channel { return ChannelPush }

func (p *APNSProvider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	token, err := p.bearerToken()
	if err != nil {
		return SendResult{}, err
	}
	host := "https://api.sandbox.push.apple.com"
	if p.production {
		host = "https://api.push.apple.com"
	}
	title := msg.Subject
	if title == "" {
		title = "Notification"
	}
	payload := map[string]any{
		"aps": map[string]any{
			"alert": map[string]string{
				"title": title,
				"body":  msg.Body,
			},
			"sound": "default",
		},
	}
	for k, v := range msg.Payload {
		payload[k] = v
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return SendResult{}, err
	}
	url := fmt.Sprintf("%s/3/device/%s", host, strings.TrimSpace(msg.Recipient))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return SendResult{}, err
	}
	req.Header.Set("Authorization", "bearer "+token)
	req.Header.Set("apns-topic", p.topic)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("Content-Type", "application/json")
	res, err := p.client.Do(req)
	if err != nil {
		return SendResult{}, err
	}
	defer res.Body.Close()
	b, _ := readLimited(res.Body, 64<<10)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return SendResult{}, vendorHTTPError(p.Name(), res.StatusCode, b)
	}
	id := res.Header.Get("apns-id")
	if id == "" {
		id = fmt.Sprintf("apns-%s", msg.ID)
	}
	return vendorAsyncResult(id), nil
}

func (p *APNSProvider) bearerToken() (string, error) {
	p.tokenMu.Lock()
	defer p.tokenMu.Unlock()
	if p.cachedJWT != "" && time.Now().Before(p.jwtExpiry.Add(-30*time.Second)) {
		return p.cachedJWT, nil
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"iss": p.teamID,
		"iat": now.Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	tok.Header["kid"] = p.keyID
	signed, err := tok.SignedString(p.key)
	if err != nil {
		return "", err
	}
	p.cachedJWT = signed
	p.jwtExpiry = now.Add(50 * time.Minute)
	return signed, nil
}

func parseAPNSPrivateKey(pemBytes []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("apns: invalid p8 pem")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// Some .p8 files are SEC1 EC private key
		key, err = x509.ParseECPrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
	}
	ec, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("apns: not ecdsa key")
	}
	return ec, nil
}
