package unit

import (
	"context"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOTPService_SendOTP(t *testing.T) {
	// Setup mini Redis
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	// NewOTPService(redis, length, expiryMinutes, maxAttempts, rateLimit)
	otpService := service.NewOTPService(redisClient, 6, 5, 3, 3)

	t.Run("Send OTP - Success", func(t *testing.T) {
		ctx := context.Background()
		email := "test@example.com"
		purpose := "login"

		otp, err := otpService.SendOTP(ctx, email, purpose)

		assert.NoError(t, err)
		assert.NotEmpty(t, otp)
		assert.Len(t, otp, 6)
		assert.Regexp(t, "^[0-9]{6}$", otp)
	})

	t.Run("Send OTP - Rate Limit Exceeded", func(t *testing.T) {
		ctx := context.Background()
		email := "limit@example.com"
		purpose := "login"

		// Generate OTPs up to rate limit (3)
		for i := 0; i < 3; i++ {
			_, err := otpService.SendOTP(ctx, email, purpose)
			assert.NoError(t, err)
		}

		// This should fail due to rate limit
		_, err := otpService.SendOTP(ctx, email, purpose)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "rate limit exceeded")
	})

	t.Run("Send Multiple OTPs - Overwrites Previous", func(t *testing.T) {
		ctx := context.Background()
		email := "overwrite@example.com"
		purpose := "login"

		otp1, err := otpService.SendOTP(ctx, email, purpose)
		assert.NoError(t, err)

		time.Sleep(100 * time.Millisecond)

		otp2, err := otpService.SendOTP(ctx, email, purpose)
		assert.NoError(t, err)

		// OTPs should be different
		assert.NotEqual(t, otp1, otp2)

		// Only the latest OTP should be valid
		// Using VerifyOTP here to check validity
		valid, err := otpService.VerifyOTP(ctx, email, purpose, otp1)
		assert.Error(t, err) // Or valid=false
		assert.False(t, valid)

		valid, err = otpService.VerifyOTP(ctx, email, purpose, otp2)
		assert.NoError(t, err)
		assert.True(t, valid)
	})
}

func TestOTPService_VerifyOTP(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	otpService := service.NewOTPService(redisClient, 6, 5, 3, 3)

	t.Run("Verify OTP - Correct Code", func(t *testing.T) {
		ctx := context.Background()
		email := "verify@example.com"
		purpose := "login"

		otp, err := otpService.SendOTP(ctx, email, purpose)
		require.NoError(t, err)

		valid, err := otpService.VerifyOTP(ctx, email, purpose, otp)
		assert.NoError(t, err)
		assert.True(t, valid)
	})

	t.Run("Verify OTP - Incorrect Code", func(t *testing.T) {
		ctx := context.Background()
		email := "wrong@example.com"
		purpose := "login"

		_, err := otpService.SendOTP(ctx, email, purpose)
		require.NoError(t, err)

		valid, err := otpService.VerifyOTP(ctx, email, purpose, "000000")
		assert.Error(t, err)
		assert.False(t, valid)
		assert.Contains(t, err.Error(), "invalid OTP")
	})

	t.Run("Verify OTP - Expired Code", func(t *testing.T) {
		ctx := context.Background()
		email := "expire@example.com"
		purpose := "login"

		// Create service with very short expiry (cannot do via int minutes easily if min is 1)
		// Assuming NewOTPService takes int minutes. So min is 1 minute.
		// Use miniredis fast forward.
		shortService := service.NewOTPService(redisClient, 6, 1, 3, 3)

		otp, err := shortService.SendOTP(ctx, email, purpose)
		require.NoError(t, err)

		// Forward time by 61 seconds
		mr.FastForward(61 * time.Second)

		valid, err := shortService.VerifyOTP(ctx, email, purpose, otp)
		assert.Error(t, err)
		assert.False(t, valid)
		assert.Contains(t, err.Error(), "OTP not found or expired")
	})

	t.Run("Verify OTP - Max Attempts Exceeded", func(t *testing.T) {
		ctx := context.Background()
		email := "attempts@example.com"
		purpose := "login"

		otp, err := otpService.SendOTP(ctx, email, purpose)
		require.NoError(t, err)

		// Try incorrect OTP 3 times
		for i := 0; i < 3; i++ {
			valid, err := otpService.VerifyOTP(ctx, email, purpose, "000000")
			assert.Error(t, err)
			assert.False(t, valid)
		}

		// Now even correct OTP should fail
		valid, err := otpService.VerifyOTP(ctx, email, purpose, otp)
		assert.Error(t, err)
		assert.False(t, valid)
		assert.Contains(t, err.Error(), "maximum verification attempts exceeded")
	})

	t.Run("Verify OTP - Single Use Enforcement", func(t *testing.T) {
		ctx := context.Background()
		email := "single@example.com"
		purpose := "login"

		otp, err := otpService.SendOTP(ctx, email, purpose)
		require.NoError(t, err)

		// First verification should succeed
		valid, err := otpService.VerifyOTP(ctx, email, purpose, otp)
		assert.NoError(t, err)
		assert.True(t, valid)

		// Second verification with same OTP should fail
		valid, err = otpService.VerifyOTP(ctx, email, purpose, otp)
		assert.Error(t, err)
		assert.False(t, valid)
		assert.Contains(t, err.Error(), "OTP not found or expired")
	})
}
