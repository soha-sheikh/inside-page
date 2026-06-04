package httpapi

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/authsvc"
)

const (
	platformAuthUserIDKey = "platformAuthUserID"
	platformAuthRoleKey   = "platformAuthRole"
)

// jwtGateMiddleware requires a valid Bearer JWT (same secret as auth) for all /v1 routes
// except GET /v1/tenant. When secret is empty, the middleware is a no-op (open API for local dev).
func jwtGateMiddleware(secret []byte) gin.HandlerFunc {
	if len(secret) == 0 {
		log.Println("WARNING: JWT gate disabled — API is unauthenticated (set JWT_SIGNING_KEY to enable)")
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet && c.Request.URL.Path == "/v1/tenant" {
			c.Next()
			return
		}
		id, role, err := authsvc.ParseBearerAccess(secret, c.GetHeader("Authorization"))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "detail": "Bearer JWT required (same JWT_SIGNING_KEY as auth service)"})
			return
		}
		c.Set(platformAuthUserIDKey, id)
		c.Set(platformAuthRoleKey, role)
		c.Next()
	}
}

func platformAuthUserID(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(platformAuthUserIDKey)
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

func platformIsAdmin(c *gin.Context) bool {
	v, ok := c.Get(platformAuthRoleKey)
	if !ok {
		return false
	}
	s, ok := v.(string)
	return ok && s == "admin"
}

// platformJWTEnforced is true when the gate middleware populated auth context.
func platformJWTEnforced(c *gin.Context) bool {
	_, ok := platformAuthUserID(c)
	return ok
}

func requirePlatformAdmin(c *gin.Context) bool {
	if !platformJWTEnforced(c) {
		return true
	}
	if !platformIsAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden", "detail": "admin role required"})
		return false
	}
	return true
}

// patientWriteAllowed: admin only or JWT subject must match patients.auth_user_id (sensitive patient self-service / GDPR).
func patientWriteAllowed(c *gin.Context, patientAuthUserID *uuid.UUID) bool {
	if !platformJWTEnforced(c) {
		return true
	}
	if platformIsAdmin(c) {
		return true
	}
	uid, ok := platformAuthUserID(c)
	if !ok {
		return false
	}
	if patientAuthUserID == nil || *patientAuthUserID == uuid.Nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden", "detail": "patient not linked to your account"})
		return false
	}
	return uid == *patientAuthUserID
}
