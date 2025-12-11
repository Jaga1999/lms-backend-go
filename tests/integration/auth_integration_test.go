package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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

// TestAuthIntegration tests the complete authentication flow
func TestAuthIntegration(t *testing.T) {
	// Setup test database
	testDB := testutil.SetupTestDB(t)
	defer testDB.TeardownTestDB(t)

	// Setup test Redis
	redisClient := testutil.SetupTestRedis(t)
	defer testutil.TeardownTestRedis(t, redisClient)
	testDB.CleanupTables(t)

	// Clean tables
	testDB.CleanupTables(t)

	// Setup repositories
	userRepo := postgres.NewUserRepository(testDB.DB)

	// Setup services
	emailService := testutil.NewMockEmailService()
	authService := service.NewAuthService(userRepo, emailService, "test-secret", "15m", "24h")

	// Setup handlers
	authHandler := handler.NewAuthHandler(authService)

	// Setup router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.RequestIDMiddleware())

	// Register routes
	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}
	}

	t.Run("Complete Auth Flow - Register and Login", func(t *testing.T) {
		// Step 1: Register a new user
		registerReq := domain.RegisterRequest{
			Name:     "Integration Test User",
			Email:    "integration@test.com",
			Password: "password123",
			Role:     domain.RoleStudent,
		}

		registerBody, _ := json.Marshal(registerReq)
		req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(registerBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var registerResp domain.APIResponse
		err := json.Unmarshal(w.Body.Bytes(), &registerResp)
		require.NoError(t, err)
		assert.True(t, registerResp.Success)

		// Step 2: Login with the registered user
		loginReq := domain.LoginRequest{
			Email:    "integration@test.com",
			Password: "password123",
		}

		loginBody, _ := json.Marshal(loginReq)
		req = httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(loginBody))
		req.Header.Set("Content-Type", "application/json")
		w = httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var loginResp domain.APIResponse
		err = json.Unmarshal(w.Body.Bytes(), &loginResp)
		require.NoError(t, err)
		assert.True(t, loginResp.Success)

		// Verify login response contains tokens
		loginData, ok := loginResp.Data.(map[string]interface{})
		assert.True(t, ok)
		assert.NotEmpty(t, loginData["access_token"])
	})

	t.Run("Register - Duplicate Email", func(t *testing.T) {
		// Register first user
		registerReq := domain.RegisterRequest{
			Name:     "First User",
			Email:    "duplicate@test.com",
			Password: "password123",
			Role:     domain.RoleStudent,
		}

		registerBody, _ := json.Marshal(registerReq)
		req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(registerBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)

		// Try to register with same email
		req = httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(registerBody))
		req.Header.Set("Content-Type", "application/json")
		w = httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)

		var resp domain.APIResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.False(t, resp.Success)
		assert.NotNil(t, resp.Error)
	})

	t.Run("Login - Invalid Credentials", func(t *testing.T) {
		loginReq := domain.LoginRequest{
			Email:    "nonexistent@test.com",
			Password: "wrongpassword",
		}

		loginBody, _ := json.Marshal(loginReq)
		req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(loginBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var resp domain.APIResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Equal(t, domain.ErrCodeInvalidCredentials, resp.Error.Code)
	})
}
