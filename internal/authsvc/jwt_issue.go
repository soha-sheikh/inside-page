package authsvc

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const defaultAccessTTL = 15 * time.Minute

// IssueAccessToken returns a compact HS256 JWT for the given user id and role.
func IssueAccessToken(secret []byte, userID uuid.UUID, role string) (string, time.Time, error) {
	if len(secret) < 32 {
		return "", time.Time{}, fmt.Errorf("jwt secret too short")
	}
	role = strings.TrimSpace(strings.ToLower(role))
	if role == "" {
		role = "user"
	}
	switch role {
	case "user", "admin", "staff", "billing", "lab", "doctor", "nurse", "pharmacy", "board":
	default:
		return "", time.Time{}, fmt.Errorf("invalid role for token: %q", role)
	}
	now := time.Now().UTC()
	exp := now.Add(defaultAccessTTL)
	claims := accessClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString(secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return s, exp, nil
}
