package util

import (
	"net/http"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const APIVersion = "v1"

// GetRequestID gets or generates a request ID
func GetRequestID(c *gin.Context) string {
	if reqID, exists := c.Get("request_id"); exists {
		return reqID.(string)
	}
	return uuid.New().String()
}

// NewResponseMeta creates response metadata
func NewResponseMeta(c *gin.Context, pagination *domain.PaginationMeta) *domain.ResponseMeta {
	return &domain.ResponseMeta{
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		RequestID:  GetRequestID(c),
		Version:    APIVersion,
		Pagination: pagination,
	}
}

// RespondSuccess sends a successful API response
func RespondSuccess(c *gin.Context, statusCode int, data interface{}) {
	response := domain.APIResponse{
		Success: true,
		Data:    data,
		Meta:    NewResponseMeta(c, nil),
	}
	c.JSON(statusCode, response)
}

// RespondSuccessWithPagination sends a successful paginated response
func RespondSuccessWithPagination(c *gin.Context, statusCode int, data interface{}, pagination *domain.PaginationMeta) {
	response := domain.APIResponse{
		Success: true,
		Data:    data,
		Meta:    NewResponseMeta(c, pagination),
	}
	c.JSON(statusCode, response)
}

// RespondError sends an error API response
func RespondError(c *gin.Context, statusCode int, code, message string, details interface{}) {
	response := domain.APIResponse{
		Success: false,
		Error: &domain.ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
		Meta: NewResponseMeta(c, nil),
	}
	c.JSON(statusCode, response)
}

// RespondValidationError sends a validation error response
func RespondValidationError(c *gin.Context, details interface{}) {
	RespondError(c, http.StatusBadRequest, domain.ErrCodeValidationError, "Validation failed", details)
}

// RespondUnauthorized sends an unauthorized error response
func RespondUnauthorized(c *gin.Context, message string) {
	RespondError(c, http.StatusUnauthorized, domain.ErrCodeUnauthorized, message, nil)
}

// RespondForbidden sends a forbidden error response
func RespondForbidden(c *gin.Context, message string) {
	RespondError(c, http.StatusForbidden, domain.ErrCodeForbidden, message, nil)
}

// RespondNotFound sends a not found error response
func RespondNotFound(c *gin.Context, message string) {
	RespondError(c, http.StatusNotFound, domain.ErrCodeNotFound, message, nil)
}

// RespondInternalError sends an internal server error response
func RespondInternalError(c *gin.Context, message string) {
	RespondError(c, http.StatusInternalServerError, domain.ErrCodeInternalError, message, nil)
}

// RespondAlreadyExists sends an already exists error response
func RespondAlreadyExists(c *gin.Context, message string) {
	RespondError(c, http.StatusConflict, domain.ErrCodeAlreadyExists, message, nil)
}

// CalculatePagination calculates pagination metadata
func CalculatePagination(page, limit int, total int64) *domain.PaginationMeta {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	return &domain.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}
