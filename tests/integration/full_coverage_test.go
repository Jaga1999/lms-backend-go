package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/handler"
	"github.com/Jaga1999/lms-backend/internal/middleware"
	"github.com/Jaga1999/lms-backend/internal/repository/postgres"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/pkg/email"
	"github.com/Jaga1999/lms-backend/tests/testutil"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFullSystemCoverage(t *testing.T) {
	// 1. Infrastructure Setup
	testDB := testutil.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)

	redisClient := testutil.SetupTestRedis(t)
	defer testutil.TeardownTestRedis(t, redisClient)

	testDB.CleanupTables(t)

	// Clear Mailhog
	err := testutil.ClearMailhog()
	require.NoError(t, err, "Failed to clear mailhog")

	// 2. Repository Setup
	userRepo := postgres.NewUserRepository(testDB.DB)
	courseRepo := postgres.NewCourseRepository(testDB.DB)
	enrollmentRepo := postgres.NewEnrollmentRepository(testDB.DB)

	// 3. Service Setup
	jwtSecret := "integration-test-secret"

	// Use REAL Email Service pointing to Mailhog
	emailService := email.NewEmailService("test@lms.com", "LMS Test", "localhost", 1026, "", "", 1)

	authService := service.NewAuthService(userRepo, emailService, jwtSecret, "15m", "24h")

	courseService := service.NewCourseService(courseRepo, userRepo, nil)

	enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

	// 4. Handler Setup
	authHandler := handler.NewAuthHandler(authService)
	courseHandler := handler.NewCourseHandler(courseService)
	enrollmentHandler := handler.NewEnrollmentHandler(enrollmentService)

	// 5. Router Setup
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestIDMiddleware())

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected Routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtSecret))
		{
			// Course Routes
			courses := protected.Group("/courses")
			{
				courses.POST("", courseHandler.CreateCourse)
				courses.GET("", courseHandler.ListCourses)
				courses.GET("/instructor", courseHandler.ListInstructorCourses)
				courses.PUT("/:id", courseHandler.UpdateCourse)
				courses.DELETE("/:id", courseHandler.DeleteCourse)
			}

			// Enrollment Routes
			enrollments := protected.Group("/enrollments")
			{
				enrollments.POST("", enrollmentHandler.EnrollInCourse)
				enrollments.GET("/my", enrollmentHandler.GetMyEnrollments)
				enrollments.GET("/course/:courseId", enrollmentHandler.GetCourseEnrollments)
			}
		}
	}

	// === SCENARIOS ===

	// Variables to store shared state
	var studentToken, instructorToken string
	var courseID int64
	var studentEmail = "student_full@test.com"
	var instructorEmail = "instructor_full@test.com"

	t.Run("1. Auth: Register Instructor", func(t *testing.T) {
		reqBody := domain.RegisterRequest{
			Name:     "Instructor John",
			Email:    instructorEmail,
			Password: "password123",
			Role:     domain.RoleInstructor,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)

		// Verify email (async)
		msgs, err := testutil.WaitForEmail(2*time.Second, 1)
		assert.NoError(t, err)
		if len(msgs) > 0 {
			// Check last email
			last := msgs[len(msgs)-1]
			assert.Equal(t, instructorEmail, last.To[0].Mailbox+"@"+last.To[0].Domain)
		}
	})

	t.Run("2. Auth: Register Student", func(t *testing.T) {
		reqBody := domain.RegisterRequest{
			Name:     "Student Jane",
			Email:    studentEmail,
			Password: "password123",
			Role:     domain.RoleStudent,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)

		// Verify email (async) - Should be 2 total now
		msgs, err := testutil.WaitForEmail(2*time.Second, 2)
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, len(msgs), 2)
	})

	t.Run("3. Auth: Login Instructor", func(t *testing.T) {
		reqBody := domain.LoginRequest{
			Email:    instructorEmail,
			Password: "password123",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		var resp domain.APIResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		data := resp.Data.(map[string]interface{})
		instructorToken = data["access_token"].(string)
		assert.NotEmpty(t, instructorToken)
	})

	t.Run("4. Auth: Login Student", func(t *testing.T) {
		reqBody := domain.LoginRequest{
			Email:    studentEmail,
			Password: "password123",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		var resp domain.APIResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		data := resp.Data.(map[string]interface{})
		studentToken = data["access_token"].(string)
		assert.NotEmpty(t, studentToken)
	})

	t.Run("5. Course: Instructor Creates Course", func(t *testing.T) {
		reqBody := domain.CreateCourseRequest{
			Title:       "Go Advanced",
			Description: "Deep dive into Go",
			Category:    "Programming",
			Level:       "advanced",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/courses", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+instructorToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		var resp domain.APIResponse
		json.Unmarshal(w.Body.Bytes(), &resp)
		data := resp.Data.(map[string]interface{})
		courseID = int64(data["id"].(float64))
		assert.Greater(t, courseID, int64(0))
	})

	t.Run("6. Course: Student Cannot Create Course", func(t *testing.T) {
		reqBody := domain.CreateCourseRequest{
			Title:       "Hacked Course",
			Description: "Illegal course",
			Category:    "Hacking",
			Level:       "beginner",
			Duration:    60,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/courses", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+studentToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("7. Course: Publish Course", func(t *testing.T) {
		reqBodyCorrect := map[string]interface{}{
			"is_published": true,
		}
		body, _ := json.Marshal(reqBodyCorrect)
		url := fmt.Sprintf("/api/v1/courses/%d", courseID)
		req := httptest.NewRequest("PUT", url, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+instructorToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("8. Enrollment: Student Enrolls", func(t *testing.T) {
		reqBody := domain.EnrollRequest{
			CourseID: courseID,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/enrollments", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+studentToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("9. Enrollment: Check My Enrollments", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/enrollments/my", nil)
		req.Header.Set("Authorization", "Bearer "+studentToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		var resp domain.APIResponse
		json.Unmarshal(w.Body.Bytes(), &resp)

		dataList, ok := resp.Data.([]interface{})
		assert.True(t, ok)
		assert.Len(t, dataList, 1)

		first := dataList[0].(map[string]interface{})
		assert.Equal(t, float64(courseID), first["course_id"])
	})

	t.Run("10. Enrollment: Student Cannot Enroll Twice", func(t *testing.T) {
		reqBody := domain.EnrollRequest{
			CourseID: courseID,
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/enrollments", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+studentToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Expecting BadRequest (400) per handler implementation finding
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

}
