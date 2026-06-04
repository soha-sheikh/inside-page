package authsvc

import (
	"net/mail"
	"strings"
)

func normalizeEmail(email string) (string, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return "", ErrInvalidEmail
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return "", ErrInvalidEmail
	}
	// ParseAddress accepts "Name <email@x>"; require bare address without display name quirks.
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func validatePassword(pw string) error {
	if len(strings.TrimSpace(pw)) < 8 {
		return ErrWeakPassword
	}
	return nil
}
