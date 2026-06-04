package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ipd/internal/tenant"
)

// @Summary Liveness check
// @Description Returns 200 when the process is up (no tenant required).
// @Tags system
// @Produce json
// @Success 200 {object} HealthzResponse
// @Router /healthz [get]
func healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// @Summary Current tenant
// @Description Resolves X-Tenant-Slug to a tenant row and returns identifiers (requires prior middleware resolution).
// @Tags tenant
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug (try: demo)"
// @Success 200 {object} TenantContextResponse
// @Failure 400 {object} ErrorResponse "missing X-Tenant-Slug"
// @Failure 404 {object} ErrorResponse "unknown tenant"
// @Failure 500 {object} ErrorResponse "lookup or context error"
// @Router /v1/tenant [get]
func tenantContext(c *gin.Context) {
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant missing from context"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"tenant_id":   t.ID.String(),
		"tenant_slug": t.Slug,
		"name":        t.Name,
	})
}
