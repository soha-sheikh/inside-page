package authsvc

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// UserListCursor is the stable sort position for keyset pagination (newest first).
type UserListCursor struct {
	CreatedAt time.Time `json:"t"`
	ID        uuid.UUID `json:"id"`
}

// EncodeListCursor returns an opaque cursor for the client to pass as `cursor` on the next request.
func EncodeListCursor(c UserListCursor) (string, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// DecodeListCursor parses the `cursor` query value from EncodeListCursor.
func DecodeListCursor(s string) (UserListCursor, error) {
	var z UserListCursor
	if s == "" {
		return z, fmt.Errorf("empty cursor")
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return z, fmt.Errorf("invalid cursor: %w", err)
	}
	if err := json.Unmarshal(raw, &z); err != nil {
		return z, fmt.Errorf("invalid cursor payload: %w", err)
	}
	if z.ID == uuid.Nil {
		return z, fmt.Errorf("invalid cursor id")
	}
	return z, nil
}
