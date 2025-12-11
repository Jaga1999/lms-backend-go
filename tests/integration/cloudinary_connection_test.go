package integration

import (
	"os"
	"testing"

	"github.com/Jaga1999/lms-backend/pkg/storage"
)

// TestCloudinaryConnection verifies that we can initialize the Cloudinary service
// and generate a signed URL using the credentials from the environment.
func TestCloudinaryConnection(t *testing.T) {
	// Credentials are loaded automatically by setup_test.go (TestMain)

	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	t.Logf("Cloud Name: %s", cloudName)
	t.Logf("API Key: %s", apiKey)
	if len(apiSecret) > 10 {
		t.Logf("API Secret: %s...", apiSecret[:10])
	}

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		t.Skip("Skipping: Cloudinary credentials not set")
	}

	// Initialize service
	service, err := storage.NewCloudinaryService(cloudName, apiKey, apiSecret)
	if err != nil {
		t.Fatalf("❌ Failed to create service: %v", err)
	}

	t.Log("✅ Cloudinary service initialized successfully!")

	// Try to get a URL (doesn't require upload, verifies SDK configuration)
	url, err := service.GetSignedURL("test-connection-check", "image", 60)
	if err != nil {
		t.Fatalf("❌ Failed to get signed URL: %v", err)
	}

	t.Logf("✅ Generated Signed URL: %s", url)
	if url == "" {
		t.Error("Generated URL is empty")
	}
}
