package authsvc

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

const defaultRefreshTTL = 30 * 24 * time.Hour

func refreshTokenHash(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}
