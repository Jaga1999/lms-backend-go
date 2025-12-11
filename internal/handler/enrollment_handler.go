package handler

import (
	"net/http"
	"strconv"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/gin-gonic/gin"
)

type EnrollmentHandler struct {
	enrollmentService *service.EnrollmentService
}

func NewEnrollmentHandler(enrollmentService *service.EnrollmentService) *EnrollmentHandler {
	return &EnrollmentHandler{enrollmentService: enrollmentService}
}

func (h *EnrollmentHandler) EnrollInCourse(c *gin.Context) {
	var req domain.EnrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid request body", err.Error())
		return
	}

	if err := util.ValidateStruct(&req); err != nil {
		util.RespondValidationError(c, err)
		return
	}

	userID := c.GetInt64("user_id")
	enrollment, err := h.enrollmentService.EnrollStudent(c.Request.Context(), userID, req.CourseID)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeAlreadyExists, err.Error(), nil)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, enrollment)
}

func (h *EnrollmentHandler) GetMyEnrollments(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req domain.ListEnrollmentsRequest

	// Bind query parameters
	if err := c.ShouldBindQuery(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid query parameters", err.Error())
		return
	}

	// Get enrollments with filters
	response, err := h.enrollmentService.GetStudentEnrollmentsWithFilters(c.Request.Context(), userID, &req)
	if err != nil {
		// Check for validation errors
		if err == domain.ErrInvalidSortField || err == domain.ErrInvalidFilter {
			util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidFilter, err.Error(), nil)
			return
		}
		util.RespondInternalError(c, "Failed to fetch enrollments")
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *EnrollmentHandler) GetCourseEnrollments(c *gin.Context) {
	courseID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid course ID", err.Error())
		return
	}

	var req domain.ListEnrollmentsRequest

	// Bind query parameters
	if err := c.ShouldBindQuery(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid query parameters", err.Error())
		return
	}

	// Get enrollments with filters
	response, err := h.enrollmentService.GetCourseEnrollmentsWithFilters(c.Request.Context(), courseID, &req)
	if err != nil {
		// Check for validation errors
		if err == domain.ErrInvalidSortField || err == domain.ErrInvalidFilter {
			util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidFilter, err.Error(), nil)
			return
		}
		util.RespondInternalError(c, "Failed to fetch enrollments")
		return
	}

	c.JSON(http.StatusOK, response)
}
