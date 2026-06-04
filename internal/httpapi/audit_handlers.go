package httpapi

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

// auditMiddleware logs mutating requests (POST/PUT/PATCH/DELETE) to the audit table.
func auditMiddleware(audit *store.AuditStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		method := c.Request.Method
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			return
		}
		if c.Writer.Status() >= 400 {
			return
		}

		var tenantID *uuid.UUID
		if t, err := tenant.FromContext(c.Request.Context()); err == nil {
			tenantID = &t.ID
		}
		var actorID *uuid.UUID
		if uid, ok := platformAuthUserID(c); ok {
			actorID = &uid
		}
		var actorRole *string
		if r := platformRoleString(c); r != "" {
			actorRole = &r
		}
		path := c.Request.URL.Path
		entry := store.AuditEntry{
			TenantID:     tenantID,
			ActorID:      actorID,
			ActorRole:    actorRole,
			Action:       method,
			ResourceType: inferResourceType(path),
			HTTPMethod:   &method,
			HTTPPath:     &path,
		}
		if err := audit.Log(c.Request.Context(), entry); err != nil {
			log.Printf("WARN audit log failed: %v", err)
		}
	}
}

func inferResourceType(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i := len(parts) - 1; i >= 0; i-- {
		if _, err := uuid.Parse(parts[i]); err != nil {
			return parts[i]
		}
	}
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return "unknown"
}

func auditLogHandler(audit *store.AuditStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !requirePlatformAdmin(c) {
			return
		}
		t, err := tenant.FromContext(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
			return
		}
		resourceType := strings.TrimSpace(c.Query("resource_type"))
		limit, _ := strconv.Atoi(c.Query("limit"))
		offset, _ := strconv.Atoi(c.Query("offset"))
		entries, err := audit.List(c.Request.Context(), t.ID, resourceType, limit, offset)
		if err != nil {
			log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
			return
		}
		if entries == nil {
			entries = []store.AuditEntry{}
		}
		c.JSON(http.StatusOK, entries)
	}
}
