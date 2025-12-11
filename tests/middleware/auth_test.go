package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/middleware"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSecret := "test-secret"

	t.Run("Valid JWT Token", func(t *testing.T) {
		// Generate valid token
		token, err := util.GenerateToken(1, "test@example.com", "student", jwtSecret, time.Hour)
		require.NoError(t, err)

		// Setup router
		router := gin.New()
		router.Use(middleware.AuthMiddleware(jwtSecret))
		router.GET("/test", func(c *gin.Context) {
			userID := c.GetInt64("user_id")
			c.JSON(http.StatusOK, gin.H{"user_id": userID})
		})

		// Make request
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Missing Authorization Header", func(t *testing.T) {
		router := gin.New()
		router.Use(middleware.AuthMiddleware(jwtSecret))
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{})
		})

		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Invalid Header Format", func(t *testing.T) {
		router := gin.New()
		router.Use(middleware.AuthMiddleware(jwtSecret))
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{})
		})

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "InvalidFormat")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Invalid Token", func(t *testing.T) {
		router := gin.New()
		router.Use(middleware.AuthMiddleware(jwtSecret))
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{})
		})

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer invalid.token.here")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("Expired Token", func(t *testing.T) {
		// Generate expired token
		token, err := util.GenerateToken(1, "test@example.com", "student", jwtSecret, 1*time.Millisecond)
		require.NoError(t, err)

		time.Sleep(10 * time.Millisecond)

		router := gin.New()
		router.Use(middleware.AuthMiddleware(jwtSecret))
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{})
		})

		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
