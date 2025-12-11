package unit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRateLimitMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Allow requests within limit", func(t *testing.T) {
		// Create middleware with 5 requests per second
		rateLimiter := middleware.RateLimitMiddleware(5, time.Second)

		router := gin.New()
		router.Use(rateLimiter)
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// Make 5 requests - all should succeed
		for i := 0; i < 5; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.1:1234"
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "Request %d should succeed", i+1)
		}
	})

	t.Run("Block requests exceeding limit", func(t *testing.T) {
		// Create middleware with 3 requests per second
		rateLimiter := middleware.RateLimitMiddleware(3, time.Second)

		router := gin.New()
		router.Use(rateLimiter)
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// Make 3 requests - should succeed
		for i := 0; i < 3; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.1:1234"
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "Request %d should succeed", i+1)
		}

		// 4th request should be rate limited
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusTooManyRequests, w.Code, "Request should be rate limited")
	})

	t.Run("Reset after time window", func(t *testing.T) {
		// Create middleware with 2 requests per 100ms
		rateLimiter := middleware.RateLimitMiddleware(2, 100*time.Millisecond)

		router := gin.New()
		router.Use(rateLimiter)
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// Make 2 requests - should succeed
		for i := 0; i < 2; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.1:1234"
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "Request %d should succeed", i+1)
		}

		// 3rd request should be rate limited
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusTooManyRequests, w.Code, "Request should be rate limited")

		// Wait for window to expire
		time.Sleep(150 * time.Millisecond)

		// New request should succeed
		req = httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Request should succeed after window reset")
	})

	t.Run("Different IPs tracked separately", func(t *testing.T) {
		// Create middleware with 2 requests per second
		rateLimiter := middleware.RateLimitMiddleware(2, time.Second)

		router := gin.New()
		router.Use(rateLimiter)
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// IP 1: Make 2 requests
		for i := 0; i < 2; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.1:1234"
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "IP1 Request %d should succeed", i+1)
		}

		// IP 1: 3rd request should be rate limited
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusTooManyRequests, w.Code, "IP1 should be rate limited")

		// IP 2: Should still be able to make requests
		for i := 0; i < 2; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.2:1234"
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "IP2 Request %d should succeed", i+1)
		}
	})

	t.Run("Sliding window behavior", func(t *testing.T) {
		// Create middleware with 3 requests per 200ms
		rateLimiter := middleware.RateLimitMiddleware(3, 200*time.Millisecond)

		router := gin.New()
		router.Use(rateLimiter)
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// Make 3 requests immediately
		for i := 0; i < 3; i++ {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = "192.168.1.1:1234"
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code, "Request %d should succeed", i+1)
		}

		// Wait 100ms (half the window)
		time.Sleep(100 * time.Millisecond)

		// Should still be rate limited
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusTooManyRequests, w.Code, "Should still be rate limited")

		// Wait another 150ms (total 250ms, past the window)
		time.Sleep(150 * time.Millisecond)

		// Should succeed now
		req = httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:1234"
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Should succeed after full window")
	})
}
