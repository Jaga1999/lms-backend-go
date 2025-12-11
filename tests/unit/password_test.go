package unit

import (
	"testing"

	"github.com/Jaga1999/lms-backend/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword(t *testing.T) {
	t.Run("Hash Password - Success", func(t *testing.T) {
		password := "password123"

		hashed, err := util.HashPassword(password)

		assert.NoError(t, err)
		assert.NotEmpty(t, hashed)
		assert.NotEqual(t, password, hashed)
		assert.True(t, len(hashed) > 50) // Bcrypt hashes are long
	})

	t.Run("Hash Same Password - Different Hashes", func(t *testing.T) {
		password := "samepassword"

		hash1, err := util.HashPassword(password)
		assert.NoError(t, err)

		hash2, err := util.HashPassword(password)
		assert.NoError(t, err)

		// Same password should produce different hashes (due to salt)
		assert.NotEqual(t, hash1, hash2)
	})

	t.Run("Hash Empty Password", func(t *testing.T) {
		password := ""

		hashed, err := util.HashPassword(password)

		assert.NoError(t, err)
		assert.NotEmpty(t, hashed)
	})

	t.Run("Hash Long Password", func(t *testing.T) {
		password := string(make([]byte, 1000))

		hashed, err := util.HashPassword(password)

		assert.Error(t, err)
		assert.Empty(t, hashed)
	})
}

func TestVerifyPassword(t *testing.T) {
	t.Run("Verify Password - Correct Password", func(t *testing.T) {
		password := "correctpassword"
		hashed, err := util.HashPassword(password)
		require.NoError(t, err)

		err = util.VerifyPassword(hashed, password)

		assert.NoError(t, err)
	})

	t.Run("Verify Password - Incorrect Password", func(t *testing.T) {
		password := "correctpassword"
		hashed, err := util.HashPassword(password)
		require.NoError(t, err)

		err = util.VerifyPassword(hashed, "wrongpassword")

		assert.Error(t, err)
	})

	t.Run("Verify Password - Empty Password", func(t *testing.T) {
		password := "password"
		hashed, err := util.HashPassword(password)
		require.NoError(t, err)

		err = util.VerifyPassword(hashed, "")

		assert.Error(t, err)
	})

	t.Run("Verify Password - Invalid Hash", func(t *testing.T) {
		err := util.VerifyPassword("invalid-hash", "password")

		assert.Error(t, err)
	})

	t.Run("Verify Password - Special Characters", func(t *testing.T) {
		password := "p@ssw0rd!#$%^&*()"
		hashed, err := util.HashPassword(password)
		require.NoError(t, err)

		err = util.VerifyPassword(hashed, password)

		assert.NoError(t, err)
	})
}
