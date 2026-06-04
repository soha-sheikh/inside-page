package authsvc

import (
	"github.com/golang-jwt/jwt/v5"
)

// accessClaims is the HS256 payload for platform + auth access tokens.
// RegisteredClaims.Subject is the auth users.id (UUID string): the stable end-user principal for RBAC
// and for platform rows such as patients.auth_user_id. Tenant context is not embedded in the JWT;
// clients send X-Tenant-Slug on platform APIs separately.
type accessClaims struct {
	Role string `json:"role,omitempty"`
	jwt.RegisteredClaims
}
