package authsvc

import (
	"github.com/gin-gonic/gin"
	nrgin "github.com/newrelic/go-agent/v3/integrations/nrgin"
	"github.com/newrelic/go-agent/v3/newrelic"

	"ipd/internal/httplog"
	"ipd/pkg/idempotency"
	"ipd/pkg/ratelimit"
)

// NewEngine builds the Gin engine for the auth service (isolated routes + optional Redis limiter).
func NewEngine(store IdentityStore, jwtSecret []byte, rl *ratelimit.Limiter, publisher EventPublisher, idem *idempotency.Store, nr *newrelic.Application) *gin.Engine {
	r := gin.New()
	if nr != nil {
		r.Use(nrgin.Middleware(nr))
	}
	r.Use(gin.Recovery())
	if httplog.AccessLogEnabled() {
		r.Use(gin.Logger())
	}
	if idem != nil {
		r.Use(idem.Middleware())
	}
	r.Use(responseTimeMiddleware())
	r.Use(ratelimit.GinMiddleware(rl))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "auth"})
	})

	h := &Handlers{Store: store, Secret: jwtSecret, Events: publisher, AppName: "auth"}
	v1 := r.Group("/v1/auth")
	v1.POST("/register", h.Register)
	v1.POST("/login", h.Login)
	v1.POST("/refresh", h.Refresh)
	v1.POST("/logout", h.Logout)

	j := v1.Group("")
	j.Use(h.RequireJWT())
	j.GET("/me", h.Me)
	j.POST("/me/gdpr-erasure", h.GDPRSelfErasure)

	admin := v1.Group("")
	admin.Use(h.RequireAdmin())
	admin.GET("/users", h.ListUsers)
	admin.POST("/users", h.AdminCreateUser)
	admin.POST("/users/:id/purge", h.AdminPurgeUser)

	u := v1.Group("")
	u.Use(h.RequireJWT())
	u.GET("/users/:id", h.GetUser)
	u.PATCH("/users/:id", h.UpdateUser)
	u.DELETE("/users/:id", h.DeleteUser)

	return r
}
