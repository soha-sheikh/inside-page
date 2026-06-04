package tenant

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestWithContext_FromContext_roundTrip(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	in := Tenant{ID: id, Slug: "demo", Name: "Demo"}

	ctx := WithContext(context.Background(), in)
	out, err := FromContext(ctx)
	require.NoError(t, err)
	require.Equal(t, in, out)
}

func TestFromContext_missing(t *testing.T) {
	_, err := FromContext(context.Background())
	require.ErrorIs(t, err, ErrNotInContext)
}

func TestFromContext_wrongType(t *testing.T) {
	ctx := context.WithValue(context.Background(), key, "not-a-tenant")
	_, err := FromContext(ctx)
	require.ErrorIs(t, err, ErrNotInContext)
}

func TestFromContext_nilUUID(t *testing.T) {
	ctx := WithContext(context.Background(), Tenant{Slug: "x", Name: "y"})
	_, err := FromContext(ctx)
	require.ErrorIs(t, err, ErrNotInContext)
}
