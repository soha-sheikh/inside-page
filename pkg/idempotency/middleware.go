package idempotency

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxIdempotencyKeyLen = 128
	maxBodyBytes         = 1 << 20 // 1 MiB max body read for fingerprint + replay
	maxStoredResponse    = 512 * 1024
	staleClaimAfter      = 120 * time.Second
	pollDeadline         = 30 * time.Second
	pollInterval         = 25 * time.Millisecond
)

// ErrPollTimeout is returned when a duplicate request waits too long for the leader.
var ErrPollTimeout = errors.New("idempotency poll timeout")

// Store persists idempotency replay metadata in Postgres (platform or auth database).
type Store struct {
	pool         *pgxpool.Pool
	tenantHeader string // e.g. "X-Tenant-Slug" for platform; empty for auth
}

// NewStore returns nil if pool is nil.
func NewStore(pool *pgxpool.Pool, tenantHeader string) *Store {
	if pool == nil {
		return nil
	}
	return &Store{pool: pool, tenantHeader: strings.TrimSpace(tenantHeader)}
}

func shaHex(parts ...[]byte) string {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func shouldSkipPath(path string) bool {
	switch {
	case path == "/healthz":
		return true
	case path == "/swagger/" || strings.HasPrefix(path, "/swagger/"):
		return true
	default:
		return false
	}
}

func isMutatingMethod(m string) bool {
	switch m {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

// resolveIdempotencyToken returns the logical idempotency token.
// Prefer Idempotency-Key when set (e.g. injected by Kong); otherwise X-Request-Id / X-Correlation-Id
// so clients and gateways can dedupe without sending the Stripe header name.
func resolveIdempotencyToken(c *gin.Context) string {
	for _, h := range []string{"Idempotency-Key", "X-Request-Id", "X-Correlation-Id"} {
		if v := strings.TrimSpace(c.GetHeader(h)); v != "" {
			return v
		}
	}
	return ""
}

// Middleware deduplicates mutating HTTP requests when an idempotency token is present:
// Idempotency-Key (after gateway injection), or X-Request-Id, or X-Correlation-Id.
// Skips: non-mutating methods, healthz/swagger, multipart bodies, bodies larger than maxBodyBytes, or no token.
func (s *Store) Middleware() gin.HandlerFunc {
	if s == nil || s.pool == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		if !isMutatingMethod(c.Request.Method) || shouldSkipPath(c.Request.URL.Path) {
			c.Next()
			return
		}
		rawKey := resolveIdempotencyToken(c)
		if rawKey == "" {
			c.Next()
			return
		}
		if len(rawKey) > maxIdempotencyKeyLen {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_idempotency_token", "detail": "Idempotency-Key / X-Request-Id / X-Correlation-Id value too long"})
			c.Abort()
			return
		}

		ct := strings.ToLower(c.GetHeader("Content-Type"))
		if strings.HasPrefix(ct, "multipart/") {
			c.Next()
			return
		}
		if c.Request.ContentLength > maxBodyBytes {
			c.Next()
			return
		}

		body, err := io.ReadAll(io.LimitReader(c.Request.Body, maxBodyBytes+1))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "read_body_failed"})
			c.Abort()
			return
		}
		if len(body) > maxBodyBytes {
			c.Request.Body = io.NopCloser(bytes.NewReader(body))
			c.Next()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))

		tenantSlug := ""
		if s.tenantHeader != "" {
			tenantSlug = strings.TrimSpace(c.GetHeader(s.tenantHeader))
		}
		bodyHash := sha256.Sum256(body)
		fp := shaHex(
			[]byte(c.Request.Method),
			[]byte("\n"),
			[]byte(c.Request.URL.Path),
			[]byte("\n"),
			[]byte(tenantSlug),
			[]byte("\n"),
			bodyHash[:],
		)
		kh := shaHex([]byte(rawKey))

		ctx := c.Request.Context()
		if time.Now().UnixNano()%97 == 0 {
			_, _ = s.pool.Exec(ctx, `DELETE FROM idempotency_requests WHERE completed_at IS NOT NULL AND completed_at < now() - interval '24 hours'`)
		}

		owner, replay, err := s.acquireOrReplay(ctx, kh, fp)
		if err != nil {
			if errors.Is(err, ErrPollTimeout) {
				c.JSON(http.StatusConflict, gin.H{"error": "idempotency_in_progress", "detail": "duplicate request while origin still processing"})
				c.Abort()
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "idempotency_failed"})
			c.Abort()
			return
		}
		if replay != nil {
			writeReplay(c, replay.status, replay.headers, replay.body)
			c.Abort()
			return
		}
		if !owner {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "idempotency_failed"})
			c.Abort()
			return
		}

		cap := newCaptureWriter(c.Writer)
		c.Writer = cap
		c.Next()

		status := cap.status
		if status == 0 {
			status = http.StatusOK
		}
		bodyOut := cap.buf.Bytes()
		if status >= 200 && status < 300 && len(bodyOut) <= maxStoredResponse {
			hdrJSON, _ := json.Marshal(headersToMap(cap.Header()))
			if err := s.complete(ctx, kh, fp, status, hdrJSON, bodyOut); err != nil {
				_, _ = s.pool.Exec(ctx, `DELETE FROM idempotency_requests WHERE key_hash = $1 AND fingerprint = $2`, kh, fp)
			}
		} else {
			_, _ = s.pool.Exec(ctx, `DELETE FROM idempotency_requests WHERE key_hash = $1 AND fingerprint = $2`, kh, fp)
		}
	}
}

type replayData struct {
	status  int
	headers map[string]string
	body    []byte
}

func headersToMap(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k, vs := range h {
		if strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Date") {
			continue
		}
		if len(vs) > 0 {
			out[k] = vs[0]
		}
	}
	return out
}

func writeReplay(c *gin.Context, status int, headers map[string]string, body []byte) {
	for k, v := range headers {
		c.Writer.Header().Set(k, v)
	}
	c.Writer.Header().Set("X-Idempotent-Replayed", "true")
	c.Writer.WriteHeader(status)
	if len(body) > 0 {
		_, _ = c.Writer.Write(body)
	}
}

type captureWriter struct {
	gin.ResponseWriter
	status int
	buf    bytes.Buffer
}

func newCaptureWriter(w gin.ResponseWriter) *captureWriter {
	return &captureWriter{ResponseWriter: w}
}

func (w *captureWriter) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *captureWriter) Write(b []byte) (int, error) {
	_, _ = w.buf.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *captureWriter) Header() http.Header {
	return w.ResponseWriter.Header()
}

func (s *Store) acquireOrReplay(ctx context.Context, kh, fp string) (bool, *replayData, error) {
	deadline := time.Now().Add(pollDeadline)
	for {
		tag, err := s.pool.Exec(ctx,
			`INSERT INTO idempotency_requests (key_hash, fingerprint) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			kh, fp,
		)
		if err != nil {
			return false, nil, err
		}
		if tag.RowsAffected() == 1 {
			return true, nil, nil
		}

		processing, done, startedAt, status, hdrJSON, body, err := s.loadRow(ctx, kh, fp)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				time.Sleep(pollInterval)
				if time.Now().After(deadline) {
					return false, nil, ErrPollTimeout
				}
				continue
			}
			return false, nil, err
		}
		if !processing && done {
			var hdr map[string]string
			if len(hdrJSON) > 0 {
				_ = json.Unmarshal(hdrJSON, &hdr)
			}
			if hdr == nil {
				hdr = map[string]string{}
			}
			return false, &replayData{status: status, headers: hdr, body: body}, nil
		}
		if processing && time.Since(startedAt) > staleClaimAfter {
			_, err := s.pool.Exec(ctx,
				`DELETE FROM idempotency_requests WHERE key_hash = $1 AND fingerprint = $2 AND processing = TRUE`,
				kh, fp,
			)
			if err != nil {
				return false, nil, err
			}
			continue
		}
		time.Sleep(pollInterval)
		if time.Now().After(deadline) {
			return false, nil, ErrPollTimeout
		}
	}
}

func (s *Store) loadRow(ctx context.Context, kh, fp string) (processing bool, done bool, startedAt time.Time, status int, hdrJSON []byte, body []byte, err error) {
	var completedAt sql.NullTime
	var statusCol sql.NullInt32
	err = s.pool.QueryRow(ctx, `
		SELECT processing, completed_at, started_at, status_code,
			COALESCE(response_headers, '{}'::jsonb),
			COALESCE(response_body, ''::bytea)
		FROM idempotency_requests
		WHERE key_hash = $1 AND fingerprint = $2
	`, kh, fp).Scan(&processing, &completedAt, &startedAt, &statusCol, &hdrJSON, &body)
	if err != nil {
		return false, false, time.Time{}, 0, nil, nil, err
	}
	done = completedAt.Valid
	if statusCol.Valid {
		status = int(statusCol.Int32)
	}
	return processing, done, startedAt, status, hdrJSON, body, nil
}

func (s *Store) complete(ctx context.Context, kh, fp string, status int, hdrJSON []byte, body []byte) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE idempotency_requests SET
			processing = FALSE,
			status_code = $3,
			response_headers = $4::jsonb,
			response_body = $5,
			completed_at = now()
		WHERE key_hash = $1 AND fingerprint = $2
	`, kh, fp, status, hdrJSON, body)
	return err
}
