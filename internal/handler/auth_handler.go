package handler

import (
	"net/http"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid request body", err.Error())
		return
	}

	if err := util.ValidateStruct(&req); err != nil {
		util.RespondValidationError(c, err)
		return
	}

	user, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeAlreadyExists, err.Error(), nil)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, user.ToResponse())
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid request body", err.Error())
		return
	}

	if err := util.ValidateStruct(&req); err != nil {
		util.RespondValidationError(c, err)
		return
	}

	response, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		util.RespondError(c, http.StatusUnauthorized, domain.ErrCodeInvalidCredentials, err.Error(), nil)
		return
	}

	util.RespondSuccess(c, http.StatusOK, response)
}
