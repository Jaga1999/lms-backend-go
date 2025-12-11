package unit

import (
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateToken(t *testing.T) {
	secret := "test-secret-key"
	expiry := 1 * time.Hour

	t.Run("Generate Token - Success", func(t *testing.T) {
		userID := int64(1)
		email := "test@example.com"
		role := "student"

		token, err := util.GenerateToken(userID, email, role, secret, expiry)

		assert.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("Generate Multiple Tokens - Different Tokens", func(t *testing.T) {
		token1, err := util.GenerateToken(1, "test1@example.com", "student", secret, expiry)
		assert.NoError(t, err)

		time.Sleep(1 * time.Second)

		token2, err := util.GenerateToken(1, "test1@example.com", "student", secret, expiry)
		assert.NoError(t, err)

		// Tokens should be different due to different timestamps
		assert.NotEqual(t, token1, token2)
	})
}

func TestValidateToken(t *testing.T) {
	secret := "test-secret-key"
	expiry := 1 * time.Hour

	t.Run("Validate Token - Valid Token", func(t *testing.T) {
		userID := int64(10)
		email := "valid@example.com"
		role := "instructor"

		token, err := util.GenerateToken(userID, email, role, secret, expiry)
		require.NoError(t, err)

		claims, err := util.ValidateToken(token, secret)

		assert.NoError(t, err)
		assert.NotNil(t, claims)
		assert.Equal(t, userID, claims.UserID)
		assert.Equal(t, email, claims.Email)
		assert.Equal(t, role, claims.Role)
	})

	t.Run("Validate Token - Expired Token", func(t *testing.T) {
		shortExpiry := 1 * time.Millisecond
		token, err := util.GenerateToken(11, "expire@example.com", "student", secret, shortExpiry)
		require.NoError(t, err)

		// Wait for expiry
		time.Sleep(10 * time.Millisecond)

		_, err = util.ValidateToken(token, secret)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "expired")
	})

	t.Run("Validate Token - Invalid Signature", func(t *testing.T) {
		token, err := util.GenerateToken(12, "test@example.com", "student", secret, expiry)
		require.NoError(t, err)

		// Try to validate with different secret
		_, err = util.ValidateToken(token, "wrong-secret")

		assert.Error(t, err)
	})

	t.Run("Validate Token - Malformed Token", func(t *testing.T) {
		_, err := util.ValidateToken("malformed.token.here", secret)

		assert.Error(t, err)
	})

	t.Run("Validate Token - Empty Token", func(t *testing.T) {
		_, err := util.ValidateToken("", secret)

		assert.Error(t, err)
	})
}

func TestJWT_EdgeCases(t *testing.T) {
	secret := "test-secret"
	expiry := 1 * time.Hour

	t.Run("Token at Exact Expiry Time", func(t *testing.T) {
		veryShortExpiry := 2 * time.Second
		token, err := util.GenerateToken(20, "edge@example.com", "student", secret, veryShortExpiry)
		require.NoError(t, err)

		// Validate immediately
		_, err = util.ValidateToken(token, secret)
		assert.NoError(t, err)

		// Wait until just before expiry
		time.Sleep(1 * time.Second)
		_, err = util.ValidateToken(token, secret)
		assert.NoError(t, err)

		// Wait until after expiry
		time.Sleep(2 * time.Second)
		_, err = util.ValidateToken(token, secret)
		assert.Error(t, err)
	})

	t.Run("Very Long Secret", func(t *testing.T) {
		longSecret := string(make([]byte, 1000))
		token, err := util.GenerateToken(21, "test@example.com", "student", longSecret, expiry)
		assert.NoError(t, err)

		claims, err := util.ValidateToken(token, longSecret)
		assert.NoError(t, err)
		assert.NotNil(t, claims)
	})
}
