package unit

import (
	"context"
	"runtime/debug"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/Jaga1999/lms-backend/pkg/logger"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenService_GenerateTokenPair(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered panic: %v", r)
			debug.PrintStack()
			t.FailNow()
		}
	}()
	logger.Init("test")
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	jwtSecret := "test-secret-key"
	accessExpiry := 15 * time.Minute
	refreshExpiry := 7 * 24 * time.Hour
	rotationEnabled := true

	tokenService := service.NewTokenService(redisClient, jwtSecret, accessExpiry, refreshExpiry, rotationEnabled)

	t.Run("Generate Token Pair - Success", func(t *testing.T) {
		ctx := context.Background()
		userID := int64(1)
		email := "test@example.com"
		role := "student"

		response, err := tokenService.GenerateTokenPair(userID, email, role)

		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.NotEmpty(t, response.AccessToken)
		assert.NotEmpty(t, response.RefreshToken)
		assert.Len(t, response.RefreshToken, 44) // Base64 encoded 32 bytes

		// Verify refresh token is stored in Redis
		key := "refresh_token:" + response.RefreshToken
		exists, err := redisClient.Exists(ctx, key)
		assert.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("Generate Multiple Token Pairs - Different Tokens", func(t *testing.T) {
		userID := int64(2)
		email := "test2@example.com"
		role := "instructor"

		response1, err := tokenService.GenerateTokenPair(userID, email, role)
		assert.NoError(t, err)

		// Wait to ensure different IAT
		time.Sleep(1 * time.Second)

		response2, err := tokenService.GenerateTokenPair(userID, email, role)
		assert.NoError(t, err)

		// Tokens should be different
		assert.NotEqual(t, response1.AccessToken, response2.AccessToken)
		assert.NotEqual(t, response1.RefreshToken, response2.RefreshToken)
	})
}

func TestTokenService_RefreshAccessToken(t *testing.T) {
	logger.Init("test")
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	jwtSecret := "test-secret-key"
	accessExpiry := 15 * time.Minute
	refreshExpiry := 7 * 24 * time.Hour

	t.Run("Refresh Token - Success Without Rotation", func(t *testing.T) {
		tokenService := service.NewTokenService(redisClient, jwtSecret, accessExpiry, refreshExpiry, false)

		// Generate initial token pair
		userID := int64(10)
		email := "refresh@example.com"
		role := "student"

		initialResponse, err := tokenService.GenerateTokenPair(userID, email, role)
		require.NoError(t, err)

		// Refresh the access token
		time.Sleep(1500 * time.Millisecond)
		refreshedResponse, err := tokenService.RefreshAccessToken(context.Background(), initialResponse.RefreshToken)

		require.NoError(t, err)
		require.NotNil(t, refreshedResponse)
		assert.NotEmpty(t, refreshedResponse.AccessToken)
		assert.Equal(t, initialResponse.RefreshToken, refreshedResponse.RefreshToken)  // Same refresh token
		assert.NotEqual(t, initialResponse.AccessToken, refreshedResponse.AccessToken) // New access token
	})

	t.Run("Refresh Token - Success With Rotation", func(t *testing.T) {
		tokenService := service.NewTokenService(redisClient, jwtSecret, accessExpiry, refreshExpiry, true)

		// Generate initial token pair
		userID := int64(11)
		email := "rotate@example.com"
		role := "instructor"

		initialResponse, err := tokenService.GenerateTokenPair(userID, email, role)
		require.NoError(t, err)

		// Refresh the access token
		time.Sleep(1 * time.Second) // Ensure different IAT for Access Token
		refreshedResponse, err := tokenService.RefreshAccessToken(context.Background(), initialResponse.RefreshToken)

		require.NoError(t, err)
		require.NotNil(t, refreshedResponse)
		assert.NotEmpty(t, refreshedResponse.AccessToken)
		assert.NotEqual(t, initialResponse.RefreshToken, refreshedResponse.RefreshToken) // New refresh token
		assert.NotEqual(t, initialResponse.AccessToken, refreshedResponse.AccessToken)   // New access token

		// Old refresh token should be invalid
		_, err = tokenService.RefreshAccessToken(context.Background(), initialResponse.RefreshToken)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid or expired refresh token")
	})

	t.Run("Refresh Token - Invalid Token", func(t *testing.T) {
		tokenService := service.NewTokenService(redisClient, jwtSecret, accessExpiry, refreshExpiry, false)

		_, err := tokenService.RefreshAccessToken(context.Background(), "invalid-token")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid or expired refresh token")
	})

	t.Run("Refresh Token - Expired Token", func(t *testing.T) {
		// Create service with very short expiry
		shortExpiry := 100 * time.Millisecond
		tokenService := service.NewTokenService(redisClient, jwtSecret, accessExpiry, shortExpiry, false)

		// Generate token
		userID := int64(12)
		response, err := tokenService.GenerateTokenPair(userID, "expire@example.com", "student")
		require.NoError(t, err)

		// Wait for expiry
		mr.FastForward(1 * time.Second)

		// Try to refresh
		_, err = tokenService.RefreshAccessToken(context.Background(), response.RefreshToken)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid or expired refresh token")
	})
}

func TestTokenService_RevokeRefreshToken(t *testing.T) {
	logger.Init("test")
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	tokenService := service.NewTokenService(redisClient, "test-secret", 15*time.Minute, 7*24*time.Hour, false)

	t.Run("Revoke Refresh Token - Success", func(t *testing.T) {
		ctx := context.Background()

		// Generate token
		response, err := tokenService.GenerateTokenPair(20, "revoke@example.com", "student")
		require.NoError(t, err)

		// Revoke token
		err = tokenService.RevokeRefreshToken(ctx, response.RefreshToken)
		assert.NoError(t, err)

		// Try to use revoked token
		_, err = tokenService.RefreshAccessToken(ctx, response.RefreshToken)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid or expired refresh token")
	})

	t.Run("Revoke Non-existent Token - No Error", func(t *testing.T) {
		ctx := context.Background()

		err := tokenService.RevokeRefreshToken(ctx, "non-existent-token")
		assert.NoError(t, err) // Should not error on non-existent token
	})
}

func TestTokenService_RevokeAllUserTokens(t *testing.T) {
	logger.Init("test")
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	tokenService := service.NewTokenService(redisClient, "test-secret", 15*time.Minute, 7*24*time.Hour, false)

	t.Run("Revoke All User Tokens - Success", func(t *testing.T) {
		ctx := context.Background()
		userID := int64(30)

		// Generate multiple tokens for the same user
		tokens := make([]string, 3)
		for i := 0; i < 3; i++ {
			response, err := tokenService.GenerateTokenPair(userID, "multi@example.com", "student")
			require.NoError(t, err)
			tokens[i] = response.RefreshToken
		}

		// Revoke all tokens for this user
		err := tokenService.RevokeAllUserTokens(ctx, userID)
		assert.NoError(t, err)

		// All tokens should be invalid
		for _, token := range tokens {
			_, err := tokenService.RefreshAccessToken(ctx, token)
			assert.Error(t, err)
		}
	})
}

func TestTokenService_EdgeCases(t *testing.T) {
	logger.Init("test")
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	tokenService := service.NewTokenService(redisClient, "test-secret", 15*time.Minute, 7*24*time.Hour, true)

	t.Run("Concurrent Token Generation", func(t *testing.T) {
		userID := int64(100)
		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func(id int) {
				_, err := tokenService.GenerateTokenPair(userID, "concurrent@example.com", "student")
				assert.NoError(t, err)
				done <- true
			}(i)
		}

		for i := 0; i < 10; i++ {
			<-done
		}
	})

	t.Run("Refresh Token Format - Base64 URL Safe", func(t *testing.T) {
		response, err := tokenService.GenerateTokenPair(101, "format@example.com", "student")
		require.NoError(t, err)

		// Should be base64 URL-safe encoded (may include padding)
		assert.Regexp(t, "^[A-Za-z0-9_-]+={0,2}$", response.RefreshToken)
	})
}
