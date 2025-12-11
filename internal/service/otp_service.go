package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/Jaga1999/lms-backend/pkg/logger"
	"go.uber.org/zap"
)

// OTPService handles OTP generation, validation, and rate limiting
type OTPService struct {
	redis         *cache.RedisClient
	length        int
	expiryMinutes int
	maxAttempts   int
	rateLimit     int // Max OTPs per hour
}

// NewOTPService creates a new OTP service
func NewOTPService(redis *cache.RedisClient, length, expiryMinutes, maxAttempts, rateLimit int) *OTPService {
	return &OTPService{
		redis:         redis,
		length:        length,
		expiryMinutes: expiryMinutes,
		maxAttempts:   maxAttempts,
		rateLimit:     rateLimit,
	}
}

// GenerateOTP generates a random OTP code
func (s *OTPService) GenerateOTP() (string, error) {
	const digits = "0123456789"
	otp := make([]byte, s.length)

	for i := range otp {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		otp[i] = digits[num.Int64()]
	}

	return string(otp), nil
}

// SendOTP generates and stores an OTP for an email
func (s *OTPService) SendOTP(ctx context.Context, email, purpose string) (string, error) {
	// Check rate limiting
	rateLimitKey := fmt.Sprintf("otp:ratelimit:%s", email)
	count, err := s.redis.Get(ctx, rateLimitKey)
	if err == nil {
		// Key exists, check count
		var currentCount int
		fmt.Sscanf(count, "%d", &currentCount)
		if currentCount >= s.rateLimit {
			return "", fmt.Errorf("rate limit exceeded: maximum %d OTPs per hour", s.rateLimit)
		}
	}

	// Generate OTP
	otp, err := s.GenerateOTP()
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %w", err)
	}

	// Store OTP in Redis
	otpKey := fmt.Sprintf("otp:%s:%s", email, purpose)
	expiry := time.Duration(s.expiryMinutes) * time.Minute

	if err := s.redis.Set(ctx, otpKey, otp, expiry); err != nil {
		return "", fmt.Errorf("failed to store OTP: %w", err)
	}

	// Initialize attempts counter
	attemptsKey := fmt.Sprintf("otp:attempts:%s:%s", email, purpose)
	if err := s.redis.Set(ctx, attemptsKey, "0", expiry); err != nil {
		logger.Warn("Failed to set attempts counter", zap.Error(err))
	}

	// Update rate limit counter
	if count == "" {
		// First OTP in this hour
		if err := s.redis.Set(ctx, rateLimitKey, "1", time.Hour); err != nil {
			logger.Warn("Failed to set rate limit counter", zap.Error(err))
		}
	} else {
		// Increment counter
		if _, err := s.redis.Increment(ctx, rateLimitKey); err != nil {
			logger.Warn("Failed to increment rate limit counter", zap.Error(err))
		}
	}

	logger.Info("OTP generated",
		zap.String("email", email),
		zap.String("purpose", purpose),
		zap.String("otp", otp), // Remove in production!
	)

	return otp, nil
}

// VerifyOTP verifies an OTP code
func (s *OTPService) VerifyOTP(ctx context.Context, email, purpose, code string) (bool, error) {
	otpKey := fmt.Sprintf("otp:%s:%s", email, purpose)
	attemptsKey := fmt.Sprintf("otp:attempts:%s:%s", email, purpose)

	// Check if OTP exists
	storedOTP, err := s.redis.Get(ctx, otpKey)
	if err != nil {
		return false, fmt.Errorf("OTP not found or expired")
	}

	// Check attempts
	attemptsStr, err := s.redis.Get(ctx, attemptsKey)
	if err != nil {
		attemptsStr = "0"
	}

	var attempts int
	fmt.Sscanf(attemptsStr, "%d", &attempts)

	if attempts >= s.maxAttempts {
		// Delete OTP after max attempts
		s.redis.Delete(ctx, otpKey, attemptsKey)
		return false, fmt.Errorf("maximum verification attempts exceeded")
	}

	// Increment attempts
	attempts++
	s.redis.Set(ctx, attemptsKey, fmt.Sprintf("%d", attempts), time.Duration(s.expiryMinutes)*time.Minute)

	// Verify OTP
	if storedOTP != code {
		logger.Warn("Invalid OTP attempt",
			zap.String("email", email),
			zap.String("purpose", purpose),
			zap.Int("attempts", attempts),
		)
		return false, fmt.Errorf("invalid OTP code")
	}

	// OTP is valid - delete it (single use)
	if err := s.redis.Delete(ctx, otpKey, attemptsKey); err != nil {
		logger.Warn("Failed to delete OTP after successful verification", zap.Error(err))
	}

	logger.Info("OTP verified successfully",
		zap.String("email", email),
		zap.String("purpose", purpose),
	)

	return true, nil
}

// GetRemainingAttempts returns the number of remaining verification attempts
func (s *OTPService) GetRemainingAttempts(ctx context.Context, email, purpose string) int {
	attemptsKey := fmt.Sprintf("otp:attempts:%s:%s", email, purpose)
	attemptsStr, err := s.redis.Get(ctx, attemptsKey)
	if err != nil {
		return s.maxAttempts
	}

	var attempts int
	fmt.Sscanf(attemptsStr, "%d", &attempts)
	remaining := s.maxAttempts - attempts
	if remaining < 0 {
		return 0
	}
	return remaining
}

// GetTTL returns the remaining time for an OTP
func (s *OTPService) GetTTL(ctx context.Context, email, purpose string) (time.Duration, error) {
	otpKey := fmt.Sprintf("otp:%s:%s", email, purpose)
	return s.redis.GetTTL(ctx, otpKey)
}
