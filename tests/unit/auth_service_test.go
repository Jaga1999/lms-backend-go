package unit

import (
	"context"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/tests/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthService_Register(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Register New User", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		emailService := testutil.NewMockEmailService()
		authService := service.NewAuthService(userRepo, emailService, "test-secret", "15m", "168h")

		req := &domain.RegisterRequest{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: "password123",
			Role:     domain.RoleStudent,
		}

		user, err := authService.Register(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, req.Name, user.Name)
		assert.Equal(t, req.Email, user.Email)
		assert.Equal(t, req.Role, user.Role)
		assert.True(t, user.IsActive)
		assert.NotEmpty(t, user.Password)
		assert.NotEqual(t, req.Password, user.Password) // Password should be hashed

		// Verify email sent
		time.Sleep(100 * time.Millisecond)
		assert.Len(t, emailService.SentEmails, 1)
		assert.Equal(t, user.Email, emailService.SentEmails[0].To[0])
		assert.Equal(t, "Welcome to LMS", emailService.SentEmails[0].Subject)
	})

	t.Run("Error - Duplicate Email", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		emailService := testutil.NewMockEmailService()
		authService := service.NewAuthService(userRepo, emailService, "test-secret", "15m", "168h")

		// Create first user
		req := &domain.RegisterRequest{
			Name:     "First User",
			Email:    "duplicate@example.com",
			Password: "password123",
			Role:     domain.RoleStudent,
		}
		_, err := authService.Register(ctx, req)
		require.NoError(t, err)

		// Try to create second user with same email
		req2 := &domain.RegisterRequest{
			Name:     "Second User",
			Email:    "duplicate@example.com",
			Password: "password456",
			Role:     domain.RoleStudent,
		}
		user, err := authService.Register(ctx, req2)

		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("Error - Repository Error", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		userRepo.CreateError = assert.AnError
		emailService := testutil.NewMockEmailService()
		authService := service.NewAuthService(userRepo, emailService, "test-secret", "15m", "168h")

		req := &domain.RegisterRequest{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: "password123",
			Role:     domain.RoleStudent,
		}

		user, err := authService.Register(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, user)
	})
}

func TestAuthService_Login(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Valid Credentials", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		emailService := testutil.NewMockEmailService()
		authService := service.NewAuthService(userRepo, emailService, "test-secret", "15m", "168h")

		// Register a user first
		registerReq := &domain.RegisterRequest{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: "password123",
			Role:     domain.RoleStudent,
		}
		_, err := authService.Register(ctx, registerReq)
		require.NoError(t, err)

		// Now try to login
		loginReq := &domain.LoginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		response, err := authService.Login(ctx, loginReq)

		require.NoError(t, err)
		assert.NotNil(t, response)
		assert.NotEmpty(t, response.AccessToken)
		assert.NotEmpty(t, response.RefreshToken)
		assert.NotNil(t, response.User)
		assert.Equal(t, loginReq.Email, response.User.Email)
	})

	t.Run("Error - Invalid Email", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		emailService := testutil.NewMockEmailService()
		authService := service.NewAuthService(userRepo, emailService, "test-secret", "15m", "168h")

		loginReq := &domain.LoginRequest{
			Email:    "nonexistent@example.com",
			Password: "password123",
		}

		response, err := authService.Login(ctx, loginReq)

		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Contains(t, err.Error(), "invalid email or password")
	})

	t.Run("Error - Invalid Password", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		emailService := testutil.NewMockEmailService()
		authService := service.NewAuthService(userRepo, emailService, "test-secret", "15m", "168h")

		// Register a user first
		registerReq := &domain.RegisterRequest{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: "password123",
			Role:     domain.RoleStudent,
		}
		_, err := authService.Register(ctx, registerReq)
		require.NoError(t, err)

		// Try to login with wrong password
		loginReq := &domain.LoginRequest{
			Email:    "test@example.com",
			Password: "wrongpassword",
		}

		response, err := authService.Login(ctx, loginReq)

		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Contains(t, err.Error(), "invalid email or password")
	})

	t.Run("Error - Inactive Account", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		emailService := testutil.NewMockEmailService()
		authService := service.NewAuthService(userRepo, emailService, "test-secret", "15m", "168h")

		// Register a user and then deactivate
		registerReq := &domain.RegisterRequest{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: "password123",
			Role:     domain.RoleStudent,
		}
		user, err := authService.Register(ctx, registerReq)
		require.NoError(t, err)

		// Deactivate the user
		user.IsActive = false
		err = userRepo.Update(ctx, user)
		require.NoError(t, err)

		// Try to login
		loginReq := &domain.LoginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		response, err := authService.Login(ctx, loginReq)

		assert.Error(t, err)
		assert.Nil(t, response)
		assert.Contains(t, err.Error(), "deactivated")
	})
}
