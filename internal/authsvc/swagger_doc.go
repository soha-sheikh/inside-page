package authsvc

import (
	"time"

	"github.com/google/uuid"
)

// AuthUserPublic is non-sensitive user data returned from list/get/me.
type AuthUserPublic struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role" example:"user" enums:"user,admin,staff,billing,lab"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AuthUserListResponse is a cursor-paginated list of users (newest first).
type AuthUserListResponse struct {
	Items      []AuthUserPublic `json:"items"`
	NextCursor string           `json:"next_cursor,omitempty"`
	Limit      int              `json:"limit"`
}

// AuthUpdateUserRequest is the JSON body for PATCH /v1/auth/users/{id}. Omit fields you do not change.
type AuthUpdateUserRequest struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
	// Role may only be changed by an admin JWT (staff, billing, lab, user, admin).
	Role *string `json:"role,omitempty"`
}

// AuthAdminCreateUserRequest is the JSON body for POST /v1/auth/users (admin-only).
type AuthAdminCreateUserRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

// AuthRegisterRequest is the JSON body for POST /v1/auth/register.
type AuthRegisterRequest struct {
	Email    string `json:"email" example:"you@example.com"`
	Password string `json:"password" example:"longpassword1"`
}

// AuthLoginRequest is the JSON body for POST /v1/auth/login.
type AuthLoginRequest struct {
	Email    string `json:"email" example:"you@example.com"`
	Password string `json:"password" example:"longpassword1"`
}

// AuthTokenResponse is returned on successful register, login, or refresh.
type AuthTokenResponse struct {
	AccessToken      string `json:"access_token"`
	TokenType        string `json:"token_type" example:"Bearer"`
	ExpiresIn        int64  `json:"expires_in" example:"900"`
	RefreshToken     string `json:"refresh_token"`
	RefreshExpiresIn int64  `json:"refresh_expires_in" example:"2592000"`
}

// AuthRefreshRequest is the JSON body for POST /v1/auth/refresh.
type AuthRefreshRequest struct {
	RefreshToken string `json:"refresh_token" example:"opaque-refresh-token" binding:"required"`
}

// AuthLogoutRequest is an optional JSON body for POST /v1/auth/logout when not sending Bearer access JWT.
type AuthLogoutRequest struct {
	RefreshToken string `json:"refresh_token,omitempty" example:"opaque-refresh-token"`
}

// AuthErrorResponse is a typical JSON error body from the auth service.
type AuthErrorResponse struct {
	Error string `json:"error" example:"invalid_credentials"`
}
