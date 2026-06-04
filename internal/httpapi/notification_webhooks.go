package httpapi

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"ipd/internal/notify"
)

// registerNotificationWebhooks mounts vendor callbacks without JWT (secured via NOTIFY_WEBHOOK_TOKEN when set).
func registerNotificationWebhooks(r *gin.Engine, svc *notify.Service) {
	if svc == nil {
		return
	}
	r.POST("/v1/notifications/webhooks/twilio", twilioStatusWebhook(svc))
}

func twilioStatusWebhook(svc *notify.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if token := strings.TrimSpace(os.Getenv("NOTIFY_WEBHOOK_TOKEN")); token != "" {
			if c.Query("token") != token && c.GetHeader("X-Notify-Token") != token {
				c.Status(http.StatusUnauthorized)
				return
			}
		}
		sid := strings.TrimSpace(c.PostForm("MessageSid"))
		if sid == "" {
			sid = strings.TrimSpace(c.PostForm("SmsSid"))
		}
		status := strings.ToLower(strings.TrimSpace(c.PostForm("MessageStatus")))
		if sid == "" {
			c.Status(http.StatusBadRequest)
			return
		}
		switch status {
		case "delivered", "read":
			n, err := svc.AcknowledgeByProviderMessageID(c.Request.Context(), sid)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"acknowledged": n})
		default:
			c.JSON(http.StatusOK, gin.H{"ignored": true, "status": status})
		}
	}
}
