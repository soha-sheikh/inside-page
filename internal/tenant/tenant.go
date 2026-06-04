package tenant

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type ctxKey struct{}

var key ctxKey

var ErrNotInContext = errors.New("tenant not in context")

type Tenant struct {
	ID   uuid.UUID
	Slug string
	Name string
}

func WithContext(ctx context.Context, t Tenant) context.Context {
	return context.WithValue(ctx, key, t)
}

func FromContext(ctx context.Context) (Tenant, error) {
	v := ctx.Value(key)
	t, ok := v.(Tenant)
	if !ok || t.ID == uuid.Nil {
		return Tenant{}, ErrNotInContext
	}
	return t, nil
}
