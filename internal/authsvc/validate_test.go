package authsvc

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := normalizeEmail("  A@B.COM ")
	require.NoError(t, err)
	require.Equal(t, "a@b.com", got)

	_, err = normalizeEmail("")
	require.ErrorIs(t, err, ErrInvalidEmail)

	_, err = normalizeEmail("not-an-email")
	require.ErrorIs(t, err, ErrInvalidEmail)
}

func TestValidatePassword(t *testing.T) {
	require.ErrorIs(t, validatePassword("short"), ErrWeakPassword)
	require.NoError(t, validatePassword("longenough"))
}
