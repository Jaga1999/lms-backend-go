package middleware

import (
	"net/http"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/gin-gonic/gin"
)

// RequireRole creates a middleware that checks if the user has one of the required roles
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			util.RespondError(c, http.StatusUnauthorized, domain.ErrCodeUnauthorized, "User role not found in context", nil)
			c.Abort()
			return
		}

		role, ok := userRole.(string)
		if !ok {
			util.RespondError(c, http.StatusUnauthorized, domain.ErrCodeUnauthorized, "Invalid user role format", nil)
			c.Abort()
			return
		}

		// Check if user has any of the required roles
		hasRole := false
		for _, requiredRole := range roles {
			if role == requiredRole {
				hasRole = true
				break
			}
		}

		if !hasRole {
			util.RespondError(c, http.StatusForbidden, domain.ErrCodeForbidden, "Insufficient permissions", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAdmin is a convenience middleware for admin-only routes
func RequireAdmin() gin.HandlerFunc {
	return RequireRole("admin")
}

// RequireInstructor is a convenience middleware for instructor and admin routes
func RequireInstructor() gin.HandlerFunc {
	return RequireRole("admin", "instructor")
}

// RequireStudent is a convenience middleware for student, instructor, and admin routes
func RequireStudent() gin.HandlerFunc {
	return RequireRole("admin", "instructor", "student")
}
