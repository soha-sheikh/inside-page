package authsvc

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const defaultListLimit = 20
const maxListLimit = 100

// Me returns the authenticated user (from JWT).
// @Summary Current user
// @Description Returns the user row for the JWT subject. Requires `Authorization: Bearer <token>`.
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} AuthUserPublic
// @Failure 401 {object} AuthErrorResponse
// @Failure 404 {object} AuthErrorResponse
// @Failure 500 {object} AuthErrorResponse
// @Router /v1/auth/me [get]
func (h *Handlers) Me(c *gin.Context) {
	uid, ok := authUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, AuthErrorResponse{Error: "unauthorized"})
		return
	}
	u, err := h.Store.UserByID(c.Request.Context(), uid)
	if errors.Is(err, ErrUserNotFound) {
		c.JSON(http.StatusNotFound, AuthErrorResponse{Error: "user_not_found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "lookup_failed"})
		return
	}
	c.JSON(http.StatusOK, u)
}

// ListUsers returns active users with cursor-based (keyset) pagination. Any valid JWT.
// @Summary List users (cursor pagination)
// @Description Newest-first keyset pagination using `cursor` from the previous response's `next_cursor`. Omit `cursor` for the first page. No full-table count.
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (default 20, max 100)" default(20)
// @Param cursor query string false "Opaque `next_cursor` from previous page"
// @Param q query string false "Filter by email substring (case-insensitive)"
// @Success 200 {object} AuthUserListResponse
// @Failure 400 {object} AuthErrorResponse
// @Failure 401 {object} AuthErrorResponse
// @Failure 500 {object} AuthErrorResponse
// @Router /v1/auth/users [get]
func (h *Handlers) ListUsers(c *gin.Context) {
	limit := parseListLimit(c)
	var after *UserListCursor
	if raw := c.Query("cursor"); raw != "" {
		cu, err := DecodeListCursor(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_cursor"})
			return
		}
		after = &cu
	}
	q := strings.TrimSpace(c.Query("q"))
	items, hasMore, err := h.Store.ListUsers(c.Request.Context(), limit, after, q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "list_failed"})
		return
	}
	resp := AuthUserListResponse{Items: items, Limit: limit}
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		nc, err := EncodeListCursor(UserListCursor{CreatedAt: last.CreatedAt, ID: last.ID})
		if err != nil {
			c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "cursor_encode_failed"})
			return
		}
		resp.NextCursor = nc
	}
	c.JSON(http.StatusOK, resp)
}

// GetUser returns one user by id. Requires Bearer JWT.
// @Summary Get user by ID
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Param id path string true "User UUID"
// @Success 200 {object} AuthUserPublic
// @Failure 401 {object} AuthErrorResponse
// @Failure 404 {object} AuthErrorResponse
// @Router /v1/auth/users/{id} [get]
func (h *Handlers) GetUser(c *gin.Context) {
	uid, ok := authUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, AuthErrorResponse{Error: "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_id"})
		return
	}
	if id != uid && !isAdmin(c) {
		c.JSON(http.StatusForbidden, AuthErrorResponse{Error: "forbidden"})
		return
	}
	u, err := h.Store.UserByID(c.Request.Context(), id)
	if errors.Is(err, ErrUserNotFound) {
		c.JSON(http.StatusNotFound, AuthErrorResponse{Error: "user_not_found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "lookup_failed"})
		return
	}
	c.JSON(http.StatusOK, u)
}

// UpdateUser updates email and/or password for the given user. Only the same user as JWT may update (self-service).
// @Summary Update user
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User UUID"
// @Param body body AuthUpdateUserRequest true "Fields to change"
// @Success 200 {object} AuthUserPublic
// @Failure 400 {object} AuthErrorResponse
// @Failure 401 {object} AuthErrorResponse
// @Failure 403 {object} AuthErrorResponse
// @Failure 404 {object} AuthErrorResponse
// @Failure 409 {object} AuthErrorResponse
// @Router /v1/auth/users/{id} [patch]
func (h *Handlers) UpdateUser(c *gin.Context) {
	uid, ok := authUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, AuthErrorResponse{Error: "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_id"})
		return
	}
	if id != uid && !isAdmin(c) {
		c.JSON(http.StatusForbidden, AuthErrorResponse{Error: "forbidden"})
		return
	}
	var body AuthUpdateUserRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_json"})
		return
	}
	if body.Email == nil && body.Password == nil && body.Role == nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "no_fields"})
		return
	}
	if body.Role != nil {
		if !isAdmin(c) {
			c.JSON(http.StatusForbidden, AuthErrorResponse{Error: "forbidden"})
			return
		}
		if err := h.Store.UpdateUserRole(c.Request.Context(), id, *body.Role); err != nil {
			if errors.Is(err, ErrInvalidPlatformRole) {
				c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_role"})
				return
			}
			if errors.Is(err, ErrUserNotFound) {
				c.JSON(http.StatusNotFound, AuthErrorResponse{Error: "user_not_found"})
				return
			}
			c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "update_failed"})
			return
		}
	}
	if body.Email == nil && body.Password == nil {
		u, err := h.Store.UserByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "lookup_failed"})
			return
		}
		c.JSON(http.StatusOK, u)
		return
	}
	var emailPtr *string
	if body.Email != nil {
		e, err := normalizeEmail(*body.Email)
		if err != nil {
			c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_email"})
			return
		}
		emailPtr = &e
	}
	var hashPtr *string
	if body.Password != nil {
		if err := validatePassword(*body.Password); err != nil {
			c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "weak_password"})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(*body.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "hash_failed"})
			return
		}
		s := string(hash)
		hashPtr = &s
	}
	if err := h.Store.UpdateUser(c.Request.Context(), id, emailPtr, hashPtr); err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			c.JSON(http.StatusConflict, AuthErrorResponse{Error: "email_taken"})
			return
		}
		if errors.Is(err, ErrUserNotFound) {
			c.JSON(http.StatusNotFound, AuthErrorResponse{Error: "user_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "update_failed"})
		return
	}
	u, err := h.Store.UserByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "lookup_failed"})
		return
	}
	c.JSON(http.StatusOK, u)
}

// DeleteUser soft-deletes the user. Only the JWT subject may delete themselves.
// @Summary Delete user (soft)
// @Description Sets deleted_at; the user can no longer log in. Requires Bearer JWT.
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Param id path string true "User UUID"
// @Success 204 "No Content"
// @Failure 401 {object} AuthErrorResponse
// @Failure 403 {object} AuthErrorResponse
// @Failure 404 {object} AuthErrorResponse
// @Router /v1/auth/users/{id} [delete]
func (h *Handlers) DeleteUser(c *gin.Context) {
	uid, ok := authUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, AuthErrorResponse{Error: "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_id"})
		return
	}
	if id != uid && !isAdmin(c) {
		c.JSON(http.StatusForbidden, AuthErrorResponse{Error: "forbidden"})
		return
	}
	if err := h.Store.SoftDeleteUser(c.Request.Context(), id); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			c.JSON(http.StatusNotFound, AuthErrorResponse{Error: "user_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "delete_failed"})
		return
	}
	c.Status(http.StatusNoContent)
}

func parseListLimit(c *gin.Context) int {
	limit := defaultListLimit
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	return limit
}
