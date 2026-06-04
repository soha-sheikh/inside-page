package authsvc

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	ginKeyAuthUserID = "authUserID"
	ginKeyAuthRole   = "authRole"
)

// RequireJWT parses Authorization: Bearer and stores the user id and role on the Gin context.
func (h *Handlers) RequireJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, role, err := ParseBearerAccess(h.Secret, c.GetHeader("Authorization"))
		if err != nil {
			c.JSON(http.StatusUnauthorized, AuthErrorResponse{Error: "unauthorized"})
			c.Abort()
			return
		}
		c.Set(ginKeyAuthUserID, id)
		c.Set(ginKeyAuthRole, role)
		c.Next()
	}
}

// RequireAdmin requires a valid JWT with role admin.
func (h *Handlers) RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, role, err := ParseBearerAccess(h.Secret, c.GetHeader("Authorization"))
		if err != nil {
			c.JSON(http.StatusUnauthorized, AuthErrorResponse{Error: "unauthorized"})
			c.Abort()
			return
		}
		if role != "admin" {
			c.JSON(http.StatusForbidden, AuthErrorResponse{Error: "forbidden"})
			c.Abort()
			return
		}
		c.Set(ginKeyAuthUserID, id)
		c.Set(ginKeyAuthRole, role)
		c.Next()
	}
}

func authUserID(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(ginKeyAuthUserID)
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

func authRole(c *gin.Context) (string, bool) {
	v, ok := c.Get(ginKeyAuthRole)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func isAdmin(c *gin.Context) bool {
	r, ok := authRole(c)
	return ok && r == "admin"
}
