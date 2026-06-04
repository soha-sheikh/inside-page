package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"ipd/internal/payment"
)

func registerPaymentWebhooks(r *gin.Engine, svc *payment.Service) {
	if svc == nil {
		return
	}
	g := r.Group("/v1/payments/webhooks")
	g.POST("/razorpay", razorpayWebhook(svc))
	g.POST("/stripe", stripeWebhook(svc))
	g.POST("/payu", payuWebhook(svc))
}

func paymentWebhookAuth(c *gin.Context) bool {
	secret := strings.TrimSpace(os.Getenv("PAYMENT_WEBHOOK_SECRET"))
	if secret == "" {
		return true
	}
	tok := c.GetHeader("X-Payment-Webhook-Token")
	if tok == "" {
		tok = c.Query("token")
	}
	return tok == secret
}

func razorpayWebhook(svc *payment.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !paymentWebhookAuth(c) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		var payload struct {
			Event   string `json:"event"`
			Payload struct {
				Payment struct {
					Entity struct {
						ID      string `json:"id"`
						OrderID string `json:"order_id"`
						Status  string `json:"status"`
					} `json:"entity"`
				} `json:"payment"`
			} `json:"payload"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
			return
		}
		if payload.Payload.Payment.Entity.Status != "captured" && payload.Event != "payment.captured" {
			c.Status(http.StatusOK)
			return
		}
		ref := payload.Payload.Payment.Entity.OrderID
		if ref == "" {
			ref = payload.Payload.Payment.Entity.ID
		}
		_, err := svc.CompleteFromWebhook(c.Request.Context(), "razorpay", ref)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "intent_not_found"})
			return
		}
		c.Status(http.StatusOK)
	}
}

func stripeWebhook(svc *payment.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !paymentWebhookAuth(c) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		var payload struct {
			Type string `json:"type"`
			Data struct {
				Object struct {
					ID     string `json:"id"`
					Status string `json:"status"`
				} `json:"object"`
			} `json:"data"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
			return
		}
		if payload.Type != "payment_intent.succeeded" && payload.Data.Object.Status != "succeeded" {
			c.Status(http.StatusOK)
			return
		}
		_, err := svc.CompleteFromWebhook(c.Request.Context(), "stripe", payload.Data.Object.ID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "intent_not_found"})
			return
		}
		c.Status(http.StatusOK)
	}
}

func payuWebhook(svc *payment.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !paymentWebhookAuth(c) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		raw, _ := c.GetRawData()
		form := map[string]string{}
		if len(raw) > 0 && raw[0] == '{' {
			_ = json.Unmarshal(raw, &form)
		} else {
			_ = c.Request.ParseForm()
			for k, v := range c.Request.PostForm {
				if len(v) > 0 {
					form[k] = v[0]
				}
			}
		}
		if form["status"] != "success" {
			c.Status(http.StatusOK)
			return
		}
		ref := form["txnid"]
		if ref == "" {
			ref = form["mihpayid"]
		}
		_, err := svc.CompleteFromWebhook(c.Request.Context(), "payu", ref)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "intent_not_found"})
			return
		}
		c.Status(http.StatusOK)
	}
}
