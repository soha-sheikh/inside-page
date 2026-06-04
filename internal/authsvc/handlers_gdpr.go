package authsvc

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// GDPRConfirmBody confirms irreversible self-erasure.
type GDPRConfirmBody struct {
	Confirm string `json:"confirm" binding:"required"`
}

// GDPRSelfErasure anonymizes the authenticated user and soft-deletes the account (right to be forgotten — PII removed).
// @Summary GDPR self-erasure
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body GDPRConfirmBody true "Must send {\"confirm\":\"DELETE_MY_ACCOUNT\"}"
// @Success 204 "No Content"
// @Router /v1/auth/me/gdpr-erasure [post]
func (h *Handlers) GDPRSelfErasure(c *gin.Context) {
	uid, ok := authUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, AuthErrorResponse{Error: "unauthorized"})
		return
	}
	var body GDPRConfirmBody
	if err := c.ShouldBindJSON(&body); err != nil || body.Confirm != "DELETE_MY_ACCOUNT" {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_confirm"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(uuid.NewString()), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "hash_failed"})
		return
	}
	if err := h.Store.AnonymizeForGDPR(c.Request.Context(), uid, string(hash)); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			c.JSON(http.StatusNotFound, AuthErrorResponse{Error: "user_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "erasure_failed"})
		return
	}
	c.Status(http.StatusNoContent)
}

// PurgeConfirmBody confirms permanent user deletion by an admin.
type PurgeConfirmBody struct {
	Confirm string `json:"confirm" binding:"required"`
}

// AdminPurgeUser permanently deletes a user row (irreversible). Admin JWT only.
// @Summary Admin hard-delete user
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User UUID"
// @Param body body PurgeConfirmBody true "Must send {\"confirm\":\"purge\"}"
// @Success 204 "No Content"
// @Router /v1/auth/users/{id}/purge [post]
func (h *Handlers) AdminPurgeUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_id"})
		return
	}
	var body PurgeConfirmBody
	if err := c.ShouldBindJSON(&body); err != nil || body.Confirm != "purge" {
		c.JSON(http.StatusBadRequest, AuthErrorResponse{Error: "invalid_confirm"})
		return
	}
	if err := h.Store.HardDeleteUser(c.Request.Context(), id); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			c.JSON(http.StatusNotFound, AuthErrorResponse{Error: "user_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, AuthErrorResponse{Error: "purge_failed"})
		return
	}
	c.Status(http.StatusNoContent)
}
