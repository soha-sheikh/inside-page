package authsvc

import "errors"

var (
	ErrDuplicateEmail        = errors.New("duplicate email")
	ErrInvalidPlatformRole   = errors.New("invalid platform role")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrWeakPassword        = errors.New("password must be at least 8 characters")
	ErrInvalidEmail        = errors.New("invalid email")
	ErrUserNotFound        = errors.New("user not found")
	ErrForbidden           = errors.New("forbidden")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)
