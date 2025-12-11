package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/Jaga1999/lms-backend/internal/repository"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/Jaga1999/lms-backend/pkg/email"
	"github.com/Jaga1999/lms-backend/pkg/logger"
	"go.uber.org/zap"
)

// PasswordResetService handles password reset operations
type PasswordResetService struct {
	userRepo     repository.UserRepository
	redis        *cache.RedisClient
	emailService *email.EmailService
	frontendURL  string
}

// NewPasswordResetService creates a new password reset service
func NewPasswordResetService(userRepo repository.UserRepository, redis *cache.RedisClient, emailService *email.EmailService, frontendURL string) *PasswordResetService {
	return &PasswordResetService{
		userRepo:     userRepo,
		redis:        redis,
		emailService: emailService,
		frontendURL:  frontendURL,
	}
}

// RequestPasswordReset generates a reset token and sends email
func (s *PasswordResetService) RequestPasswordReset(ctx context.Context, email string) error {
	// Check if user exists
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		// Don't reveal if email exists or not for security
		logger.Info("Password reset requested for non-existent email", zap.String("email", email))
		return nil
	}

	// Generate reset token
	token, err := s.generateResetToken()
	if err != nil {
		return fmt.Errorf("failed to generate reset token: %w", err)
	}

	// Store token in Redis with 1 hour expiry
	key := fmt.Sprintf("password_reset:%s", token)
	if err := s.redis.Set(ctx, key, fmt.Sprintf("%d", user.ID), time.Hour); err != nil {
		return fmt.Errorf("failed to store reset token: %w", err)
	}

	// Send reset email
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, token)

	emailData := map[string]interface{}{
		"Name":        user.Name,
		"AppName":     "LMS Platform",
		"ResetURL":    resetURL,
		"ExpiryHours": 1,
	}

	html, err := s.emailService.RenderTemplate("templates/password_reset.html", emailData)
	if err != nil {
		logger.Error("Failed to render password reset email", zap.Error(err))
		return fmt.Errorf("failed to render email template: %w", err)
	}

	s.emailService.SendAsync(ctx, []string{email}, "Reset Your Password", html)

	logger.Info("Password reset email sent", zap.String("email", email))
	return nil
}

// ResetPassword validates token and updates password
func (s *PasswordResetService) ResetPassword(ctx context.Context, token, newPassword string) error {
	// Validate token
	key := fmt.Sprintf("password_reset:%s", token)
	userIDStr, err := s.redis.Get(ctx, key)
	if err != nil {
		return fmt.Errorf("invalid or expired reset token")
	}

	var userID int64
	if _, err := fmt.Sscanf(userIDStr, "%d", &userID); err != nil {
		return fmt.Errorf("invalid token data")
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Hash new password
	hashedPassword, err := util.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	user.Password = hashedPassword
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Delete reset token (single use)
	if err := s.redis.Delete(ctx, key); err != nil {
		logger.Warn("Failed to delete reset token", zap.Error(err))
	}

	logger.Info("Password reset successful", zap.Int64("user_id", userID))
	return nil
}

// generateResetToken generates a cryptographically secure reset token
func (s *PasswordResetService) generateResetToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
