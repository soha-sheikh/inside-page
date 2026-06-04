package authsvc

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestListCursor_roundTrip(t *testing.T) {
	c := UserListCursor{CreatedAt: time.Now().UTC().Truncate(time.Millisecond), ID: uuid.New()}
	s, err := EncodeListCursor(c)
	require.NoError(t, err)
	got, err := DecodeListCursor(s)
	require.NoError(t, err)
	require.Equal(t, c.ID, got.ID)
	require.Equal(t, c.CreatedAt.UnixMilli(), got.CreatedAt.UnixMilli())
}

func TestDecodeListCursor_empty(t *testing.T) {
	_, err := DecodeListCursor("")
	require.Error(t, err)
}
