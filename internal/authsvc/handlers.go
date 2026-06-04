package authsvc

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// EventPublisher emits optional out-of-band messages (Kafka, etc.).
type EventPublisher interface {
	Publish(ctx context.Context, key, value []byte) error
}

// Handlers exposes HTTP endpoints for the auth atomic service.
type Handlers struct {
	Store   IdentityStore
	Secret  []byte
	Events  EventPublisher
	AppName string
}

// Register creates a user and returns an access token.
// @Summary Register user
// @Description Creates a user in the auth service and returns a JWT access token. Implemented by the auth microservice; same path behind Kong.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body AuthRegisterRequest true "Credentials"
// @Success 201 {object} AuthTokenResponse "access_token, refresh_token (rotation on refresh), expirations in seconds"
// @Failure 400 {object} AuthErrorResponse
// @Failure 409 {object} AuthErrorResponse
// @Failure 500 {object} AuthErrorResponse
// @Router /v1/auth/register [post]
func (h *Handlers) Register(c *gin.Context) {
	var req AuthRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	email, err := normalizeEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_email"})
		return
	}
	if err := validatePassword(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "weak_password"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "hash_failed"})
		return
	}
	id, err := h.Store.CreateUser(c.Request.Context(), email, string(hash))
	if errors.Is(err, ErrDuplicateEmail) {
		c.JSON(http.StatusConflict, gin.H{"error": "email_taken"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "register_failed"})
		return
	}
	pair, err := h.issueTokenPair(c, id, "user")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token_failed"})
		return
	}
	h.emitUserRegistered(id, email)
	c.JSON(http.StatusCreated, pair)
}

// Login validates credentials and returns an access token.
// @Summary Login
// @Description Validates email/password in the auth service and returns access + refresh tokens. Implemented by the auth microservice; same path behind Kong.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body AuthLoginRequest true "Credentials"
// @Success 200 {object} AuthTokenResponse
// @Failure 400 {object} AuthErrorResponse
// @Failure 401 {object} AuthErrorResponse
// @Failure 500 {object} AuthErrorResponse
// @Router /v1/auth/login [post]
func (h *Handlers) Login(c *gin.Context) {
	var req AuthLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	email, err := normalizeEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_email"})
		return
	}
	id, hash, role, err := h.Store.UserByEmail(c.Request.Context(), email)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login_failed"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials"})
		return
	}
	pair, err := h.issueTokenPair(c, id, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token_failed"})
		return
	}
	c.JSON(http.StatusOK, pair)
}

func (h *Handlers) issueTokenPair(c *gin.Context, userID uuid.UUID, role string) (AuthTokenResponse, error) {
	token, exp, err := IssueAccessToken(h.Secret, userID, role)
	if err != nil {
		return AuthTokenResponse{}, err
	}
	rt, rtExp, err := h.Store.CreateRefreshSession(c.Request.Context(), userID)
	if err != nil {
		return AuthTokenResponse{}, err
	}
	ttl := time.Until(exp).Seconds()
	if ttl < 1 {
		ttl = 1
	}
	rtTTL := time.Until(rtExp).Seconds()
	if rtTTL < 1 {
		rtTTL = 1
	}
	return AuthTokenResponse{
		AccessToken:      token,
		TokenType:        "Bearer",
		ExpiresIn:        int64(ttl),
		RefreshToken:     rt,
		RefreshExpiresIn: int64(rtTTL),
	}, nil
}

// Refresh rotates the refresh token and returns a new access token.
// @Summary Refresh access token
// @Description Exchanges a valid refresh token for new access and refresh tokens (refresh rotation).
// @Tags auth
// @Accept json
// @Produce json
// @Param body body AuthRefreshRequest true "Refresh token"
// @Success 200 {object} AuthTokenResponse
// @Failure 400 {object} AuthErrorResponse
// @Failure 401 {object} AuthErrorResponse
// @Failure 500 {object} AuthErrorResponse
// @Router /v1/auth/refresh [post]
func (h *Handlers) Refresh(c *gin.Context) {
	var req AuthRefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	id, role, newRT, rtExp, err := h.Store.RotateRefreshSession(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_refresh_token"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "refresh_failed"})
		return
	}
	tok, exp, err := IssueAccessToken(h.Secret, id, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token_failed"})
		return
	}
	ttl := time.Until(exp).Seconds()
	if ttl < 1 {
		ttl = 1
	}
	rtTTL := time.Until(rtExp).Seconds()
	if rtTTL < 1 {
		rtTTL = 1
	}
	c.JSON(http.StatusOK, AuthTokenResponse{
		AccessToken:      tok,
		TokenType:        "Bearer",
		ExpiresIn:        int64(ttl),
		RefreshToken:     newRT,
		RefreshExpiresIn: int64(rtTTL),
	})
}

// Logout revokes refresh sessions: all sessions for the Bearer subject, or one session via refresh_token body.
// @Summary Logout
// @Description Invalidates refresh token(s). Send Authorization Bearer access JWT to revoke every refresh session for that user, or send JSON refresh_token to revoke only that session. Access JWTs remain valid until they expire.
// @Tags auth
// @Accept json
// @Produce json
// @Param Authorization header string false "Bearer access JWT — revokes all refresh sessions for the token subject"
// @Param body body AuthLogoutRequest false "Use when not sending Bearer: revoke only this refresh token"
// @Success 204 "sessions revoked"
// @Failure 400 {object} AuthErrorResponse
// @Failure 401 {object} AuthErrorResponse
// @Failure 500 {object} AuthErrorResponse
// @Router /v1/auth/logout [post]
func (h *Handlers) Logout(c *gin.Context) {
	ctx := c.Request.Context()
	authz := strings.TrimSpace(c.GetHeader("Authorization"))
	if authz != "" {
		id, _, err := ParseBearerAccess(h.Secret, authz)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "detail": "invalid or missing Bearer access token"})
			return
		}
		if err := h.Store.RevokeAllRefreshSessions(ctx, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "logout_failed"})
			return
		}
		c.Status(http.StatusNoContent)
		return
	}

	var body AuthLogoutRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json", "detail": "send Authorization Bearer or JSON {\"refresh_token\":\"...\"}"})
		return
	}
	if strings.TrimSpace(body.RefreshToken) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "logout_requires_bearer_or_refresh_token"})
		return
	}
	if err := h.Store.RevokeRefreshSession(ctx, body.RefreshToken); err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_refresh_token"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "logout_failed"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) emitUserRegistered(id uuid.UUID, email string) {
	if h.Events == nil {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"event_type":  "user.registered",
		"user_id":     id.String(),
		"email":       email,
		"occurred_at": time.Now().UTC().Format(time.RFC3339Nano),
		"service":     firstNonEmpty(h.AppName, "auth"),
	})
	if err != nil {
		log.Printf("auth events marshal: %v", err)
		return
	}
	ev := h.Events
	key := []byte(id.String())
	go func() {
		ctx2, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := ev.Publish(ctx2, key, payload); err != nil {
			log.Printf("auth events publish: %v", err)
		}
	}()
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
