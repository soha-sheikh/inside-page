package httpapi

import (
	"context"

	"github.com/gin-gonic/gin"
	nrgin "github.com/newrelic/go-agent/v3/integrations/nrgin"
	"github.com/newrelic/go-agent/v3/newrelic"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "ipd/docs" // generated OpenAPI (run: make swagger)

	"ipd/internal/httplog"
	"ipd/internal/notify"
	"ipd/internal/payment"
	"ipd/internal/store"
	"ipd/internal/tenant"
	"ipd/pkg/idempotency"
	"ipd/pkg/ratelimit"
)

// TenantLookup resolves a tenant slug for the API (implemented by *store.TenantStore and test fakes).
type TenantLookup interface {
	ResolveBySlug(ctx context.Context, slug string) (tenant.Tenant, error)
}

// NewEngine builds the Gin engine with routes and middleware.
// platform may be nil (e.g. tests); hospital/patient routes are omitted when nil.
// jwtSigningKey enables Bearer JWT verification on /v1 (except GET /v1/tenant) when len >= 32; empty slice leaves the API open.
// idem enables Idempotency-Key replay for mutating requests when non-nil.
func NewEngine(lookup TenantLookup, platform *store.PlatformStore, audit *store.AuditStore, notifications *notify.Service, payments *payment.Service, jwtSigningKey []byte, idem *idempotency.Store, rl *ratelimit.Limiter, nr *newrelic.Application) *gin.Engine {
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
	r.Use(ResponseTimeMiddleware())
	if platform != nil {
		r.MaxMultipartMemory = 32 << 20 // CSV bulk import
	}

	r.GET("/healthz", healthz)

	swaggerStatic := ginSwagger.WrapHandler(swaggerFiles.Handler)
	r.GET("/swagger/*any", func(c *gin.Context) {
		p := c.Request.URL.Path
		if p == "/swagger/" || p == "/swagger/index.html" {
			serveSwaggerIndex(c)
			return
		}
		swaggerStatic(c)
	})

	v1 := r.Group("/v1")
	v1.Use(ratelimit.GinMiddleware(rl))
	v1.Use(tenantMiddleware(lookup))
	v1.Use(jwtGateMiddleware(jwtSigningKey))
	if platform != nil {
		v1.Use(tenantAccessMiddleware(platform))
	}
	if platform != nil {
		v1.Use(hospitalRBACMiddleware(platform))
	}
	if audit != nil {
		v1.Use(auditMiddleware(audit))
	}
	v1.GET("/tenant", tenantContext)
	if platform != nil {
		registerHospitalRoutes(v1, platform, notifications, payments)
	}
	if audit != nil {
		v1.GET("/audit-log", auditLogHandler(audit))
	}
	registerNotificationRoutes(v1, notifications)
	registerNotificationWebhooks(r, notifications)
	registerPaymentWebhooks(r, payments)

	if platform != nil {
		registerFHIRRoutes(r, lookup, platform, jwtSigningKey)
	}

	return r
}
