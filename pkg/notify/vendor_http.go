package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func vendorHTTPClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second}
}

func vendorPostJSON(ctx context.Context, client *http.Client, endpoint string, headers map[string]string, body any) (int, []byte, error) {
	if client == nil {
		client = vendorHTTPClient()
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res.StatusCode, b, nil
}

func vendorPostForm(ctx context.Context, client *http.Client, endpoint string, headers map[string]string, form url.Values) (int, []byte, error) {
	if client == nil {
		client = vendorHTTPClient()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res.StatusCode, b, nil
}

func vendorAsyncResult(id string) SendResult {
	return SendResult{ProviderMessageID: id, Acknowledged: false}
}

func vendorSyncResult(id string) SendResult {
	return SendResult{ProviderMessageID: id, Acknowledged: true}
}

func vendorHTTPError(provider string, status int, body []byte) error {
	msg := strings.TrimSpace(string(body))
	if len(msg) > 512 {
		msg = msg[:512] + "…"
	}
	return fmt.Errorf("%s: http %d: %s", provider, status, msg)
}

func envRequired(keys ...string) bool {
	for _, k := range keys {
		if strings.TrimSpace(envGet(k)) == "" {
			return false
		}
	}
	return true
}

func envGet(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func readLimited(r io.Reader, n int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, n))
}
