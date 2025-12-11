package handler

import (
	"net/http"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/gin-gonic/gin"
)

// PasswordResetHandler handles password reset requests
type PasswordResetHandler struct {
	service *service.PasswordResetService
}

// NewPasswordResetHandler creates a new password reset handler
func NewPasswordResetHandler(service *service.PasswordResetService) *PasswordResetHandler {
	return &PasswordResetHandler{service: service}
}

// RequestPasswordResetRequest represents the request to initiate password reset
type RequestPasswordResetRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// ResetPasswordRequest represents the request to reset password
type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// RequestPasswordReset handles POST /api/v1/auth/forgot-password
func (h *PasswordResetHandler) RequestPasswordReset(c *gin.Context) {
	var req RequestPasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid request body", err.Error())
		return
	}

	if err := util.ValidateStruct(req); err != nil {
		util.RespondValidationError(c, err)
		return
	}

	if err := h.service.RequestPasswordReset(c.Request.Context(), req.Email); err != nil {
		util.RespondInternalError(c, "Failed to process password reset request")
		return
	}

	util.RespondSuccess(c, http.StatusOK, gin.H{
		"message": "If the email exists, a password reset link has been sent",
	})
}

// ResetPassword handles POST /api/v1/auth/reset-password
func (h *PasswordResetHandler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid request body", err.Error())
		return
	}

	if err := util.ValidateStruct(req); err != nil {
		util.RespondValidationError(c, err)
		return
	}

	if err := h.service.ResetPassword(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid or expired reset token", err.Error())
		return
	}

	util.RespondSuccess(c, http.StatusOK, gin.H{
		"message": "Password reset successful",
	})
}
