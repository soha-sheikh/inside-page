package authsvc

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestParseBearerUserID_roundTrip(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	id := uuid.New()
	tok, _, err := IssueAccessToken(secret, id, "user")
	require.NoError(t, err)

	got, err := ParseBearerUserID(secret, "Bearer "+tok)
	require.NoError(t, err)
	require.Equal(t, id, got)

	id2, role, err := ParseBearerAccess(secret, "Bearer "+tok)
	require.NoError(t, err)
	require.Equal(t, id, id2)
	require.Equal(t, "user", role)
}

func TestParseBearerUserID_invalid(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	_, err := ParseBearerUserID(secret, "not-bearer")
	require.Error(t, err)
}

func TestParseBearerAccess_rejectsUnknownRole(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	_, _, err := IssueAccessToken(secret, uuid.New(), "superuser")
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid role")
}

func TestParseBearerAccess_staffRole(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	id := uuid.New()
	tok, _, err := IssueAccessToken(secret, id, "staff")
	require.NoError(t, err)
	_, role, err := ParseBearerAccess(secret, "Bearer "+tok)
	require.NoError(t, err)
	require.Equal(t, "staff", role)
}
