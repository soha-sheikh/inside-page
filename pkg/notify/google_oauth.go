package notify

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type googleTokenCache struct {
	mu    sync.Mutex
	byKey map[string]cachedGoogleToken
}

type cachedGoogleToken struct {
	token     string
	expiresAt time.Time
}

var googleTokens googleTokenCache

func googleAccessToken(ctx context.Context, serviceAccountJSON []byte, scope string) (string, error) {
	var sa struct {
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
	}
	if err := json.Unmarshal(serviceAccountJSON, &sa); err != nil {
		return "", fmt.Errorf("parse service account: %w", err)
	}
	if sa.ClientEmail == "" || sa.PrivateKey == "" {
		return "", fmt.Errorf("service account missing client_email or private_key")
	}
	cacheKey := sa.ClientEmail + "|" + scope
	googleTokens.mu.Lock()
	if c, ok := googleTokens.byKey[cacheKey]; ok && time.Now().Before(c.expiresAt.Add(-30*time.Second)) {
		googleTokens.mu.Unlock()
		return c.token, nil
	}
	googleTokens.mu.Unlock()

	key, err := parseGooglePrivateKey([]byte(sa.PrivateKey))
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"iss":   sa.ClientEmail,
		"scope": scope,
		"aud":   "https://oauth2.googleapis.com/token",
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := tok.SignedString(key)
	if err != nil {
		return "", err
	}
	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	form.Set("assertion", signed)
	status, resp, err := vendorPostForm(ctx, vendorHTTPClient(), "https://oauth2.googleapis.com/token", nil, form)
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", vendorHTTPError("google_oauth", status, resp)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(resp, &out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("google oauth: empty access_token")
	}
	exp := now.Add(time.Duration(out.ExpiresIn) * time.Second)
	googleTokens.mu.Lock()
	if googleTokens.byKey == nil {
		googleTokens.byKey = make(map[string]cachedGoogleToken)
	}
	googleTokens.byKey[cacheKey] = cachedGoogleToken{token: out.AccessToken, expiresAt: exp}
	googleTokens.mu.Unlock()
	return out.AccessToken, nil
}

func parseGooglePrivateKey(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("google: invalid private key pem")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("google: not rsa private key")
	}
	return rsaKey, nil
}
