package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
)

// TestMain runs before all tests in the integration package
func TestMain(m *testing.M) {
	// Load test environment variables from env/.env.test.example
	envPath := filepath.Join("..", "..", "env", ".env.test.example")

	// Try to load the env file, but don't fail if it doesn't exist
	_ = godotenv.Load(envPath)

	// Run tests
	code := m.Run()

	os.Exit(code)
}
