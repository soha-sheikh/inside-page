package authsvc

import (
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// ParseBearerUserID extracts the JWT subject (user id) from Authorization: Bearer <token>.
// Deprecated: use ParseBearerAccess for role-aware parsing.
func ParseBearerUserID(secret []byte, authHeader string) (uuid.UUID, error) {
	id, _, err := ParseBearerAccess(secret, authHeader)
	return id, err
}

// ParseBearerAccess extracts subject (user id) and role from Authorization: Bearer <token>.
// Missing role claim defaults to "user" for backward compatibility.
func ParseBearerAccess(secret []byte, authHeader string) (uuid.UUID, string, error) {
	if len(secret) < 32 {
		return uuid.Nil, "", fmt.Errorf("jwt secret too short")
	}
	raw := strings.TrimSpace(authHeader)
	if raw == "" {
		return uuid.Nil, "", fmt.Errorf("missing authorization")
	}
	const pfx = "Bearer "
	if len(raw) < len(pfx) || !strings.EqualFold(raw[:len(pfx)], pfx) {
		return uuid.Nil, "", fmt.Errorf("invalid authorization scheme")
	}
	tokenStr := strings.TrimSpace(raw[len(pfx):])
	if tokenStr == "" {
		return uuid.Nil, "", fmt.Errorf("missing token")
	}
	var claims accessClaims
	_, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return uuid.Nil, "", err
	}
	if claims.Subject == "" {
		return uuid.Nil, "", fmt.Errorf("missing sub")
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, "", err
	}
	role := strings.TrimSpace(strings.ToLower(claims.Role))
	if role == "" {
		role = "user"
	}
	switch role {
	case "user", "admin", "staff", "billing", "lab", "doctor", "nurse", "pharmacy", "board":
	default:
		return uuid.Nil, "", fmt.Errorf("invalid role claim")
	}
	return id, role, nil
}
