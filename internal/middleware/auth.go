package middleware

import (
	"net/http"
	"strings"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates JWT tokens
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			util.RespondError(c, http.StatusUnauthorized, domain.ErrCodeUnauthorized, "Authorization header required", nil)
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			util.RespondError(c, http.StatusUnauthorized, domain.ErrCodeUnauthorized, "Invalid authorization header format", nil)
			c.Abort()
			return
		}

		token := parts[1]
		claims, err := util.ValidateToken(token, jwtSecret)
		if err != nil {
			util.RespondError(c, http.StatusUnauthorized, domain.ErrCodeTokenExpired, "Invalid or expired token", err.Error())
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)

		c.Next()
	}
}
