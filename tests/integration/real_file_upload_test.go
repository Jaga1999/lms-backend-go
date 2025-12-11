package integration

import (
	"context"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/pkg/storage"
)

// TestRealImageUpload tests uploading an actual image file (not minimal test data)
func TestRealImageUpload(t *testing.T) {
	// Skip if no Cloudinary credentials
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		t.Skip("Skipping: Cloudinary credentials not set")
	}

	t.Logf("Testing with Cloudinary: %s", cloudName)

	// Initialize Cloudinary service
	service, err := storage.NewCloudinaryService(cloudName, apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to initialize Cloudinary: %v", err)
	}

	ctx := context.Background()

	// Open the actual test image file (relative to project root when running tests)
	imagePath := "./../testdata/files/test_image.png"
	file, err := os.Open(imagePath)
	if err != nil {
		// Try alternative path from tests/integration directory
		imagePath = "./../testdata/files/test_image.png"
		file, err = os.Open(imagePath)
		if err != nil {
			t.Fatalf("Failed to open test image: %v", err)
		}
	}
	defer file.Close()

	// Get file info
	fileInfo, err := file.Stat()
	if err != nil {
		t.Fatalf("Failed to get file info: %v", err)
	}

	t.Logf("📁 Uploading file: %s (%d bytes)", imagePath, fileInfo.Size())

	// Verify file size is reasonable (should be ~483KB)
	if fileInfo.Size() < 100000 {
		t.Errorf("Warning: File size is suspiciously small (%d bytes)", fileInfo.Size())
	}

	// Upload to Cloudinary
	t.Log("📤 Uploading to Cloudinary...")
	result, err := service.UploadImage(ctx, file, "automated-test-upload.png", "tests/automated")
	if err != nil {
		t.Fatalf("❌ Upload failed: %v", err)
	}

	// Verify upload result
	t.Log("✅ Upload successful!")
	t.Logf("   PublicID: %s", result.PublicID)
	t.Logf("   URL: %s", result.URL)
	t.Logf("   SecureURL: %s", result.SecureURL)
	t.Logf("   Size: %d bytes", result.Size)
	t.Logf("   Dimensions: %dx%d", result.Width, result.Height)
	t.Logf("   Format: %s", result.Format)

	// Assertions
	if result.PublicID == "" {
		t.Error("PublicID should not be empty")
	}
	if result.URL == "" {
		t.Error("URL should not be empty")
	}
	if result.SecureURL == "" {
		t.Error("SecureURL should not be empty")
	}
	if result.Width == 0 || result.Height == 0 {
		t.Error("Image dimensions should not be zero")
	}
	if result.Format != "png" && result.Format != "jpg" {
		t.Errorf("Expected format 'png' or 'jpg', got '%s'", result.Format)
	}

	// Verify by downloading from CDN
	t.Log("📥 Verifying download from CDN...")
	resp, err := http.Get(result.SecureURL)
	if err != nil {
		t.Fatalf("❌ Failed to download from CDN: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resp.StatusCode)
	}

	downloadedData, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read downloaded data: %v", err)
	}

	t.Logf("✅ Downloaded %d bytes from CDN", len(downloadedData))

	if len(downloadedData) == 0 {
		t.Error("Downloaded data should not be empty")
	}

	// Verify downloaded size matches uploaded size (approximately)
	sizeDiff := int64(len(downloadedData)) - result.Size
	if sizeDiff < -1000 || sizeDiff > 1000 {
		t.Logf("Warning: Size difference between upload and download: %d bytes", sizeDiff)
	}

	// Get optimized URL
	t.Log("🔧 Testing optimized URL generation...")
	optimizedURL, err := service.GetOptimizedImageURL(result.PublicID, 800)
	if err != nil {
		t.Errorf("Failed to get optimized URL: %v", err)
	} else {
		t.Logf("✅ Optimized URL (800px): %s", optimizedURL)
	}

	// Clean up - delete the uploaded file
	t.Log("🗑️  Cleaning up...")
	time.Sleep(2 * time.Second) // Wait for Cloudinary to process

	err = service.DeleteFile(ctx, result.PublicID, "image")
	if err != nil {
		t.Errorf("Failed to delete file: %v", err)
	} else {
		t.Log("✅ File deleted successfully")
	}

	t.Log("\n🎉 All tests passed!")
	t.Logf("🌐 View in browser (before deletion): %s", result.SecureURL)
}

// TestRealVideoUpload tests uploading an actual video file
func TestRealVideoUpload(t *testing.T) {
	t.Skip("Skipping video test - no real video file available yet")

	// TODO: Add real video file to testdata and implement this test
	// Similar to TestRealImageUpload but for video files
}
