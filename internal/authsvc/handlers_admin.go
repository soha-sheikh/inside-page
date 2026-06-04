package authsvc

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// AdminCreateUser provisions an operator with email, password, and role (admin-only route).
// @Summary Create user (admin)
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body AuthAdminCreateUserRequest true "New user"
// @Success 201 {object} AuthUserPublic
// @Failure 400 {object} AuthErrorResponse
// @Failure 401 {object} AuthErrorResponse
// @Failure 409 {object} AuthErrorResponse
// @Failure 500 {object} AuthErrorResponse
// @Router /v1/auth/users [post]
func (h *Handlers) AdminCreateUser(c *gin.Context) {
	var req AuthAdminCreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_json"})
		return
	}
	email, err := normalizeEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_email"})
		return
	}
	if err := validatePassword(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "weak_password"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "hash_failed"})
		return
	}
	id, err := h.Store.CreateUserWithRole(c.Request.Context(), email, string(hash), req.Role)
	if err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			c.JSON(http.StatusConflict, AuthErrorResponse{Error: "email_taken"})
			return
		}
		if errors.Is(err, ErrInvalidPlatformRole) {
			c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_role"})
			return
		}
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "register_failed"})
		return
	}
	u, err := h.Store.UserByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "lookup_failed"})
		return
	}
	c.JSON(http.StatusCreated, u)
}
