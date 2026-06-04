package authsvc

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func responseTimeMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		ms := time.Since(start).Milliseconds()
		c.Header("X-Response-Time", fmt.Sprintf("%dms", ms))
		c.Header("Server-Timing", fmt.Sprintf("app;dur=%d", ms))
	}
}
