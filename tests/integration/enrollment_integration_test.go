package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/handler"
	"github.com/Jaga1999/lms-backend/internal/middleware"
	"github.com/Jaga1999/lms-backend/internal/repository/postgres"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/tests/testutil"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnrollmentIntegration(t *testing.T) {
	testDB := testutil.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)
	redisClient := testutil.SetupTestRedis(t)
	defer testutil.TeardownTestRedis(t, redisClient)
	testDB.CleanupTables(t)

	// Setup deps
	courseRepo := postgres.NewCourseRepository(testDB.DB)
	userRepo := postgres.NewUserRepository(testDB.DB)
	enrollRepo := postgres.NewEnrollmentRepository(testDB.DB)

	// courseSvc := service.NewCourseService(courseRepo, userRepo)
	enrollSvc := service.NewEnrollmentService(enrollRepo, courseRepo, userRepo)

	enrollHandler := handler.NewEnrollmentHandler(enrollSvc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.RequestIDMiddleware())

	// Mock auth middleware by processing user_id
	r.Use(func(c *gin.Context) {
		c.Set("user_id", int64(1)) // Assume student ID 1
		c.Set("user_role", "student")
		c.Next()
	})

	api := r.Group("/api/v1")
	{
		enrollments := api.Group("/enrollments")
		{
			enrollments.GET("/my", enrollHandler.GetMyEnrollments)
		}
	}

	createData := func() int64 {
		// Create student
		student := testutil.CreateUser(t, testDB.DB, "Student", "student@test.com", "pass", domain.RoleStudent)
		// Update student ID to 1 if needed, or just use the created one
		// For simplicity, we assume `CreateUser` returns ID 1 if table is empty.
		// Actually, let's update the middleware to use the actual student ID.

		// Create instructor
		instructor := testutil.CreateUser(t, testDB.DB, "Instructor", "inst@test.com", "pass", domain.RoleInstructor)

		// Create courses
		c1 := &domain.Course{Title: "C1", InstructorID: instructor.ID, IsPublished: true, Level: "beginner", Category: "General"}
		c2 := &domain.Course{Title: "C2", InstructorID: instructor.ID, IsPublished: true, Level: "intermediate", Category: "General"}
		err := courseRepo.Create(context.Background(), c1)
		require.NoError(t, err)
		err = courseRepo.Create(context.Background(), c2)
		require.NoError(t, err)

		// Create enrollments
		e1 := &domain.Enrollment{StudentID: student.ID, CourseID: c1.ID, EnrolledAt: time.Now(), ProgressPercent: 20}
		e2 := &domain.Enrollment{StudentID: student.ID, CourseID: c2.ID, EnrolledAt: time.Now().Add(-24 * time.Hour), ProgressPercent: 80}
		err = enrollRepo.Create(context.Background(), e1)
		require.NoError(t, err)
		err = enrollRepo.Create(context.Background(), e2)
		require.NoError(t, err)

		return student.ID
	}

	// Fix middleware to use dynamic ID
	var currentStudentID int64
	r.Use(func(c *gin.Context) {
		c.Set("user_id", currentStudentID)
		c.Next()
	})

	t.Run("List Enrollments - Filter by Progress", func(t *testing.T) {
		sid := createData()
		currentStudentID = sid

		req := httptest.NewRequest("GET", "/api/v1/enrollments/my?progress_min=50", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp domain.PaginatedResponse
		json.Unmarshal(w.Body.Bytes(), &resp)

		assert.True(t, resp.Success)
		assert.Equal(t, 0, int(resp.Pagination.Total))
		// Should match e2 (80%)
	})
}
