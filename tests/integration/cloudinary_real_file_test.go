package integration

import (
	"context"
	"os"
	"testing"

	"github.com/Jaga1999/lms-backend/pkg/storage"
)

// TestCloudinaryWithRealFile tests upload with an actual image file
func TestCloudinaryWithRealFile(t *testing.T) {
	// Skip if no Cloudinary credentials
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		t.Skip("Skipping: Cloudinary credentials not set")
	}

	// Initialize service
	service, err := storage.NewCloudinaryService(cloudName, apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	ctx := context.Background()

	// Open real image file
	file, err := os.Open("../../testdata/files/test_image.png")
	if err != nil {
		t.Fatalf("Failed to open test image: %v", err)
	}
	defer file.Close()

	t.Log("Uploading real image file...")
	result, err := service.UploadImage(ctx, file, "real-test-image.png", "tests/real")
	if err != nil {
		t.Fatalf("Upload failed: %v", err)
	}

	t.Logf("Upload Result:")
	t.Logf("  PublicID: %s", result.PublicID)
	t.Logf("  URL: %s", result.URL)
	t.Logf("  SecureURL: %s", result.SecureURL)
	t.Logf("  Format: %s", result.Format)
	t.Logf("  Size: %d", result.Size)
	t.Logf("  Width: %d", result.Width)
	t.Logf("  Height: %d", result.Height)

	if result.PublicID == "" {
		t.Fatal("PublicID is empty!")
	}

	// Clean up
	service.DeleteFile(ctx, result.PublicID, "image")
	t.Log("✅ Test passed!")
}
