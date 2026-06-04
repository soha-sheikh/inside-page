package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ipd/internal/notify"
	"ipd/internal/tenant"
	n "ipd/pkg/notify"
)

func registerNotificationRoutes(v1 *gin.RouterGroup, svc *notify.Service) {
	if svc == nil {
		return
	}
	g := v1.Group("/notifications")
	g.POST("", enqueueNotification(svc))
	g.GET("/:id", getNotification(svc))
	g.POST("/:id/ack", ackNotification(svc))
}

type enqueueNotificationRequest struct {
	Channel        string         `json:"channel" binding:"required"`
	Recipient      string         `json:"recipient" binding:"required"`
	Subject        string         `json:"subject"`
	Body           string         `json:"body" binding:"required"`
	Provider       string         `json:"provider"`
	IdempotencyKey string         `json:"idempotency_key"`
	MaxAttempts    int            `json:"max_attempts"`
	Payload        map[string]any `json:"payload"`
}

func enqueueNotification(svc *notify.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req enqueueNotificationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
			return
		}
		t, err := tenant.FromContext(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant_context"})
			return
		}
		ch := n.Channel(req.Channel)
		if !ch.Valid() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_channel"})
			return
		}
		msg, err := svc.Enqueue(c.Request.Context(), n.EnqueueRequest{
			TenantSlug:     t.Slug,
			IdempotencyKey: req.IdempotencyKey,
			Channel:        ch,
			Provider:       req.Provider,
			Recipient:      req.Recipient,
			Subject:        req.Subject,
			Body:           req.Body,
			Payload:        req.Payload,
			MaxAttempts:    req.MaxAttempts,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusAccepted, msg)
	}
}

func getNotification(svc *notify.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		msg, err := svc.Get(c.Request.Context(), c.Param("id"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		t, err := tenant.FromContext(c.Request.Context())
		if err != nil || msg.TenantSlug != t.Slug {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		c.JSON(http.StatusOK, msg)
	}
}

type ackNotificationRequest struct {
	ProviderMessageID string `json:"provider_message_id"`
}

func ackNotification(svc *notify.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req ackNotificationRequest
		_ = c.ShouldBindJSON(&req)
		msg, err := svc.Get(c.Request.Context(), c.Param("id"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		t, err := tenant.FromContext(c.Request.Context())
		if err != nil || msg.TenantSlug != t.Slug {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		if err := svc.Acknowledge(c.Request.Context(), c.Param("id"), req.ProviderMessageID); err != nil {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		updated, _ := svc.Get(c.Request.Context(), c.Param("id"))
		c.JSON(http.StatusOK, updated)
	}
}
