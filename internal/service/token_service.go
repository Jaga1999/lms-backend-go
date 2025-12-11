package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/Jaga1999/lms-backend/pkg/logger"
	"go.uber.org/zap"
)

// TokenService handles JWT and refresh token operations
type TokenService struct {
	redis              *cache.RedisClient
	jwtSecret          string
	accessTokenExpiry  time.Duration
	refreshTokenExpiry time.Duration
	rotationEnabled    bool
}

// NewTokenService creates a new token service
func NewTokenService(redis *cache.RedisClient, jwtSecret string, accessExpiry, refreshExpiry time.Duration, rotationEnabled bool) *TokenService {
	return &TokenService{
		redis:              redis,
		jwtSecret:          jwtSecret,
		accessTokenExpiry:  accessExpiry,
		refreshTokenExpiry: refreshExpiry,
		rotationEnabled:    rotationEnabled,
	}
}

// GenerateTokenPair generates both access and refresh tokens
func (s *TokenService) GenerateTokenPair(userID int64, email, role string) (*domain.LoginResponse, error) {
	// Generate access token
	accessToken, err := util.GenerateToken(userID, email, role, s.jwtSecret, s.accessTokenExpiry)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := s.generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token in Redis
	if err := s.storeRefreshToken(context.Background(), refreshToken, userID, email, role); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &domain.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         nil, // Will be set by caller
	}, nil
}

// generateRefreshToken generates a cryptographically secure refresh token
func (s *TokenService) generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// storeRefreshToken stores a refresh token in Redis
func (s *TokenService) storeRefreshToken(ctx context.Context, token string, userID int64, email, role string) error {
	key := fmt.Sprintf("refresh_token:%s", token)
	value := fmt.Sprintf("%d:%s:%s", userID, email, role)

	return s.redis.Set(ctx, key, value, s.refreshTokenExpiry)
}

// RefreshAccessToken generates a new access token using a refresh token
func (s *TokenService) RefreshAccessToken(ctx context.Context, refreshToken string) (*domain.RefreshTokenResponse, error) {
	// Validate refresh token
	key := fmt.Sprintf("refresh_token:%s", refreshToken)
	value, err := s.redis.Get(ctx, key)
	if err != nil {
		logger.Warn("Invalid or expired refresh token", zap.Error(err))
		return nil, fmt.Errorf("invalid or expired refresh token")
	}

	// Parse user data from stored value
	// Parse user data from stored value
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		logger.Error("Invalid refresh token data format")
		return nil, fmt.Errorf("invalid refresh token data")
	}

	userID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		logger.Error("Failed to parse user ID", zap.Error(err))
		return nil, fmt.Errorf("invalid refresh token data")
	}
	email := parts[1]
	role := parts[2]

	// Generate new access token
	accessToken, err := util.GenerateToken(userID, email, role, s.jwtSecret, s.accessTokenExpiry)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	response := &domain.RefreshTokenResponse{
		AccessToken: accessToken,
		ExpiresIn:   int64(s.accessTokenExpiry.Seconds()),
	}

	// Token rotation: generate new refresh token
	if s.rotationEnabled {
		// Delete old refresh token
		if err := s.redis.Delete(ctx, key); err != nil {
			logger.Warn("Failed to delete old refresh token", zap.Error(err))
		}

		// Generate new refresh token
		newRefreshToken, err := s.generateRefreshToken()
		if err != nil {
			return nil, fmt.Errorf("failed to generate new refresh token: %w", err)
		}

		// Store new refresh token
		if err := s.storeRefreshToken(ctx, newRefreshToken, userID, email, role); err != nil {
			return nil, fmt.Errorf("failed to store new refresh token: %w", err)
		}

		response.RefreshToken = newRefreshToken

		logger.Info("Refresh token rotated",
			zap.Int64("user_id", userID),
			zap.String("email", email),
		)
	} else {
		// Return the same refresh token
		response.RefreshToken = refreshToken
	}

	return response, nil
}

// RevokeRefreshToken revokes a refresh token (logout)
func (s *TokenService) RevokeRefreshToken(ctx context.Context, refreshToken string) error {
	key := fmt.Sprintf("refresh_token:%s", refreshToken)

	// Check if token exists
	exists, err := s.redis.Exists(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to check refresh token: %w", err)
	}

	if !exists {
		// Token already revoked or doesn't exist, treat as success
		return nil
	}

	// Delete the token
	if err := s.redis.Delete(ctx, key); err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}

	logger.Info("Refresh token revoked", zap.String("token", refreshToken[:10]+"..."))
	return nil
}

// RevokeAllUserTokens revokes all refresh tokens for a user
func (s *TokenService) RevokeAllUserTokens(ctx context.Context, userID int64) error {
	// Get all refresh token keys
	pattern := "refresh_token:*"
	keys, err := s.redis.Keys(ctx, pattern)
	if err != nil {
		return fmt.Errorf("failed to get refresh tokens: %w", err)
	}

	// Check each token and delete if it belongs to the user
	for _, key := range keys {
		value, err := s.redis.Get(ctx, key)
		if err != nil {
			continue
		}

		parts := strings.Split(value, ":")
		if len(parts) < 1 {
			continue
		}

		tokenUserID, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			continue
		}

		if tokenUserID == userID {
			if err := s.redis.Delete(ctx, key); err != nil {
				logger.Warn("Failed to delete user token", zap.Error(err), zap.String("key", key))
			}
		}
	}

	logger.Info("All user tokens revoked", zap.Int64("user_id", userID))
	return nil
}
