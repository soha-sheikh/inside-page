package httpapi

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/payment"
	"ipd/internal/store"
	"ipd/internal/tenant"
	p "ipd/pkg/payment"
)

func registerPaymentRoutes(v1 *gin.RouterGroup, h *hospitalHandlers) {
	if h == nil || h.payments == nil {
		return
	}
	svc := h.payments
	v1.POST("/hospitals/:hospital_id/payment-intents", createPaymentIntent(svc))
	v1.GET("/hospitals/:hospital_id/payment-intents/:intent_id", getPaymentIntent(svc))
	v1.POST("/hospitals/:hospital_id/payment-intents/:intent_id/confirm", confirmPaymentIntent(svc))
	v1.POST("/hospitals/:hospital_id/bills/:bill_id/payment-intents", createBillPaymentIntent(svc, h.platform))
}

type createPaymentIntentBody struct {
	Channel        string         `json:"channel" binding:"required"`
	AmountCents    int            `json:"amount_cents" binding:"required"`
	Currency       string         `json:"currency"`
	Provider       string         `json:"provider"`
	BillID         string         `json:"bill_id"`
	IdempotencyKey string         `json:"idempotency_key"`
	PayerReference string         `json:"payer_reference"`
	MaxAttempts    int            `json:"max_attempts"`
	Metadata       map[string]any `json:"metadata"`
}

func createPaymentIntent(svc *payment.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !requireBillingDesk(c) {
			return
		}
		var body createPaymentIntentBody
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
			return
		}
		t, hospitalID, ok := paymentHospitalContext(c)
		if !ok {
			return
		}
		ch := p.Channel(body.Channel)
		if !ch.Valid() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_channel"})
			return
		}
		var billID *uuid.UUID
		if body.BillID != "" {
			b, err := uuid.Parse(body.BillID)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bill_id"})
				return
			}
			billID = &b
		}
		intent, err := svc.Create(c.Request.Context(), p.CreateIntentRequest{
			TenantSlug:     t.Slug,
			HospitalID:     hospitalID,
			BillID:         billID,
			IdempotencyKey: body.IdempotencyKey,
			Channel:        ch,
			Provider:       body.Provider,
			AmountCents:    body.AmountCents,
			Currency:       body.Currency,
			PayerReference: body.PayerReference,
			Metadata:       body.Metadata,
			MaxAttempts:    body.MaxAttempts,
		})
		if err != nil {
			log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
			return
		}
		c.JSON(http.StatusAccepted, intent)
	}
}

func createBillPaymentIntent(svc *payment.Service, platform *store.PlatformStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !requireBillingDesk(c) {
			return
		}
		var body createPaymentIntentBody
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
			return
		}
		t, hospitalID, ok := paymentHospitalContext(c)
		if !ok {
			return
		}
		billID, err := uuid.Parse(c.Param("bill_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bill_id"})
			return
		}
		doc, err := platform.GetBillDocument(c.Request.Context(), t.ID, hospitalID, billID)
		if err != nil {
			if errors.Is(err, store.ErrBillNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "bill_not_found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
			return
		}
		if doc.Bill.Status != "issued" {
			c.JSON(http.StatusConflict, gin.H{"error": "bill_not_payable"})
			return
		}
		amount := body.AmountCents
		if amount <= 0 {
			amount = doc.Bill.TotalCents
		}
		ch := p.Channel(body.Channel)
		if body.Channel == "" {
			ch = p.ChannelUPI
		}
		if !ch.Valid() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_channel"})
			return
		}
		intent, err := svc.Create(c.Request.Context(), p.CreateIntentRequest{
			TenantSlug:     t.Slug,
			HospitalID:     hospitalID,
			BillID:         &billID,
			IdempotencyKey: body.IdempotencyKey,
			Channel:        ch,
			Provider:       body.Provider,
			AmountCents:    amount,
			Currency:       body.Currency,
			PayerReference: body.PayerReference,
			Metadata:       body.Metadata,
			MaxAttempts:    body.MaxAttempts,
		})
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
			return
		}
		c.JSON(http.StatusAccepted, intent)
	}
}

func getPaymentIntent(svc *payment.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		intent, err := svc.Get(c.Request.Context(), c.Param("intent_id"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		t, hospitalID, ok := paymentHospitalContext(c)
		if !ok {
			return
		}
		if intent.TenantSlug != t.Slug || intent.HospitalID != hospitalID.String() {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		c.JSON(http.StatusOK, intent)
	}
}

type confirmPaymentIntentBody struct {
	ProviderPaymentID string `json:"provider_payment_id"`
}

func confirmPaymentIntent(svc *payment.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !requireBillingDesk(c) {
			return
		}
		var body confirmPaymentIntentBody
		_ = c.ShouldBindJSON(&body)
		t, hospitalID, ok := paymentHospitalContext(c)
		if !ok {
			return
		}
		intent, err := svc.Get(c.Request.Context(), c.Param("intent_id"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		if intent.TenantSlug != t.Slug || intent.HospitalID != hospitalID.String() {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		updated, err := svc.Confirm(c.Request.Context(), intent.ID, body.ProviderPaymentID)
		if err != nil {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, updated)
	}
}

func paymentHospitalContext(c *gin.Context) (tenant.Tenant, uuid.UUID, bool) {
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant_context"})
		return tenant.Tenant{}, uuid.Nil, false
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return tenant.Tenant{}, uuid.Nil, false
	}
	return t, hospitalID, true
}
