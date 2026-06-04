package authsvc

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestIssueAccessToken_roundTrip(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	id := uuid.New()
	s, exp, err := IssueAccessToken(secret, id, "admin")
	require.NoError(t, err)
	require.True(t, exp.After(time.Now()))

	var claims accessClaims
	_, err = jwt.ParseWithClaims(s, &claims, func(t *jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	require.NoError(t, err)
	require.Equal(t, id.String(), claims.Subject)
	require.Equal(t, "admin", claims.Role)
}

func TestIssueAccessToken_shortSecret(t *testing.T) {
	_, _, err := IssueAccessToken([]byte("short"), uuid.New(), "user")
	require.Error(t, err)
}

func TestIssueAccessToken_invalidRole(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	_, _, err := IssueAccessToken(secret, uuid.New(), "root")
	require.Error(t, err)
}
