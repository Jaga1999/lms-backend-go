package handler

import (
	"net/http"
	"strconv"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/gin-gonic/gin"
)

type CourseHandler struct {
	courseService *service.CourseService
}

func NewCourseHandler(courseService *service.CourseService) *CourseHandler {
	return &CourseHandler{courseService: courseService}
}

func (h *CourseHandler) CreateCourse(c *gin.Context) {
	var req domain.CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid request body", err.Error())
		return
	}

	if err := util.ValidateStruct(&req); err != nil {
		util.RespondValidationError(c, err)
		return
	}

	userRole := domain.UserRole(c.GetString("user_role"))
	if userRole != domain.RoleInstructor && userRole != domain.RoleAdmin {
		util.RespondError(c, http.StatusForbidden, domain.ErrCodeForbidden, "Only instructors can create courses", nil)
		return
	}

	userID := c.GetInt64("user_id")
	course, err := h.courseService.CreateCourse(c.Request.Context(), &req, userID)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInternalError, err.Error(), nil)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, course)
}

func (h *CourseHandler) GetCourse(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid course ID", err.Error())
		return
	}

	course, err := h.courseService.GetCourse(c.Request.Context(), id)
	if err != nil {
		util.RespondNotFound(c, "Course not found")
		return
	}

	util.RespondSuccess(c, http.StatusOK, course)
}

func (h *CourseHandler) UpdateCourse(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid course ID", err.Error())
		return
	}

	var req domain.UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid request body", err.Error())
		return
	}

	userID := c.GetInt64("user_id")
	userRole := domain.UserRole(c.GetString("user_role"))

	course, err := h.courseService.UpdateCourse(c.Request.Context(), id, &req, userID, userRole)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeForbidden, err.Error(), nil)
		return
	}

	util.RespondSuccess(c, http.StatusOK, course)
}

func (h *CourseHandler) DeleteCourse(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid course ID", err.Error())
		return
	}

	userID := c.GetInt64("user_id")
	userRole := domain.UserRole(c.GetString("user_role"))

	err = h.courseService.DeleteCourse(c.Request.Context(), id, userID, userRole)
	if err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeForbidden, err.Error(), nil)
		return
	}

	util.RespondSuccess(c, http.StatusOK, gin.H{"message": "Course deleted successfully"})
}

func (h *CourseHandler) ListCourses(c *gin.Context) {
	var req domain.ListCoursesRequest

	// Bind query parameters
	if err := c.ShouldBindQuery(&req); err != nil {
		util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidRequest, "Invalid query parameters", err.Error())
		return
	}

	// Get courses with filters
	response, err := h.courseService.ListCoursesWithFilters(c.Request.Context(), &req)
	if err != nil {
		// Check for validation errors
		if err == domain.ErrInvalidSortField || err == domain.ErrInvalidLevel ||
			err == domain.ErrSearchTooShort || err == domain.ErrSearchTooLong {
			util.RespondError(c, http.StatusBadRequest, domain.ErrCodeInvalidFilter, err.Error(), nil)
			return
		}
		util.RespondInternalError(c, "Failed to fetch courses")
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *CourseHandler) ListInstructorCourses(c *gin.Context) {
	userID := c.GetInt64("user_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	courses, err := h.courseService.ListInstructorCourses(c.Request.Context(), userID, limit, offset)
	if err != nil {
		util.RespondInternalError(c, "Failed to fetch courses")
		return
	}

	util.RespondSuccess(c, http.StatusOK, courses)
}
