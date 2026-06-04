package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

type tenantAccessChecker interface {
	UserHasTenantAccess(ctx context.Context, tenantID, authUserID uuid.UUID) (bool, error)
}

func tenantMiddleware(lookup TenantLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.GetHeader("X-Tenant-Slug")
		if slug == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing X-Tenant-Slug header"})
			return
		}
		t, err := lookup.ResolveBySlug(c.Request.Context(), slug)
		if errors.Is(err, store.ErrTenantNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "unknown tenant"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "tenant lookup failed"})
			return
		}
		c.Request = c.Request.WithContext(tenant.WithContext(c.Request.Context(), t))
		c.Next()
	}
}

func tenantAccessMiddleware(access tenantAccessChecker) gin.HandlerFunc {
	if access == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		if !platformJWTEnforced(c) {
			c.Next()
			return
		}
		t, err := tenant.FromContext(c.Request.Context())
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
			return
		}
		uid, ok := platformAuthUserID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		allowed, err := access.UserHasTenantAccess(c.Request.Context(), t.ID, uid)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "tenant access lookup failed"})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":  "forbidden",
				"detail": "authenticated user has no access to the requested tenant",
				"rbac":   "require_tenant_access",
			})
			return
		}
		c.Next()
	}
}
