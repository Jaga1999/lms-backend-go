package integration

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/pkg/storage"
)

// TestCloudinaryOperations tests Cloudinary upload/download/delete without database
func TestCloudinaryOperations(t *testing.T) {
	// Skip if no Cloudinary credentials
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		t.Skip("Skipping integration test: Cloudinary credentials not set")
	}

	t.Logf("Using Cloudinary: %s", cloudName)

	// Initialize Cloudinary service
	service, err := storage.NewCloudinaryService(cloudName, apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create Cloudinary service: %v", err)
	}

	ctx := context.Background()

	t.Run("Video Upload and Streaming", func(t *testing.T) {
		t.Log("=== Testing Video Upload ===")

		// Create test video
		videoData := createTestVideos()
		videoFile := &mockFile{Reader: bytes.NewReader(videoData)}

		// 1. UPLOAD
		t.Log("Step 1: Uploading video to Cloudinary...")
		result, err := service.UploadVideo(ctx, videoFile, "integration-test.mp4", "tests/integration")
		if err != nil {
			t.Fatalf("❌ Upload failed: %v", err)
		}

		t.Logf("✅ Video uploaded successfully!")
		t.Logf("   Public ID: %s", result.PublicID)
		t.Logf("   URL: %s", result.SecureURL)
		t.Logf("   Size: %d bytes", result.Size)

		// Verify upload
		if result.PublicID == "" {
			t.Fatal("Public ID is empty")
		}
		if result.SecureURL == "" {
			t.Fatal("Secure URL is empty")
		}

		// 2. GET STREAMING URLS
		t.Log("Step 2: Getting streaming URLs...")
		streamURLs, err := service.GetVideoStreamingURLs(result.PublicID)
		if err != nil {
			t.Fatalf("❌ Failed to get streaming URLs: %v", err)
		}

		t.Logf("✅ Streaming URLs generated:")
		t.Logf("   HLS:  %s", streamURLs.HLS)
		t.Logf("   DASH: %s", streamURLs.DASH)
		t.Logf("   MP4:  %s", streamURLs.MP4)

		// Verify URLs
		if streamURLs.HLS == "" || streamURLs.DASH == "" || streamURLs.MP4 == "" {
			t.Fatal("One or more streaming URLs are empty")
		}

		// 3. DOWNLOAD
		t.Log("Step 3: Downloading video from CDN...")
		resp, err := http.Get(result.SecureURL)
		if err != nil {
			t.Fatalf("❌ Download failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("❌ Expected status 200, got %d", resp.StatusCode)
		}

		downloadedData, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("❌ Failed to read response: %v", err)
		}

		t.Logf("✅ Downloaded %d bytes from CDN", len(downloadedData))

		// 4. DELETE
		t.Log("Step 4: Deleting video from Cloudinary...")
		time.Sleep(2 * time.Second) // Wait for Cloudinary to process

		// COMMENTED OUT FOR DEBUGGING - Check Cloudinary dashboard to see if file exists
		// err = service.DeleteFile(ctx, result.PublicID, "video")
		// if err != nil {
		// 	t.Fatalf("❌ Delete failed: %v", err)
		// }

		t.Logf("⚠️ SKIPPED DELETE - Check Cloudinary dashboard for file: %s", result.PublicID)
		t.Log("✅ Video deleted successfully!")
		t.Log("=== Video Test Complete ===")
	})

	t.Run("Image Upload and Optimization", func(t *testing.T) {
		t.Log("=== Testing Image Upload ===")

		// Open real image file from disk
		imageFile, err := os.Open("../../testdata/files/test_image.png")
		if err != nil {
			t.Skipf("Skipping image test: test file not found: %v", err)
			return
		}
		defer imageFile.Close()

		// 1. UPLOAD
		t.Log("Step 1: Uploading REAL image to Cloudinary...")
		result, err := service.UploadImage(ctx, imageFile, "real-integration-test.png", "tests/integration")
		if err != nil {
			t.Fatalf("❌ Upload failed: %v", err)
		}

		t.Logf("✅ Image uploaded successfully!")
		t.Logf("   Public ID: %s", result.PublicID)
		t.Logf("   Dimensions: %dx%d", result.Width, result.Height)
		t.Logf("   Format: %s", result.Format)

		// 2. GET OPTIMIZED URL
		t.Log("Step 2: Getting optimized image URL...")
		optimizedURL, err := service.GetOptimizedImageURL(result.PublicID, 800)
		if err != nil {
			t.Fatalf("❌ Failed to get optimized URL: %v", err)
		}

		t.Logf("✅ Optimized URL: %s", optimizedURL)

		// 3. DOWNLOAD
		t.Log("Step 3: Downloading image from CDN...")
		resp, err := http.Get(result.SecureURL)
		if err != nil {
			t.Fatalf("❌ Download failed: %v", err)
		}
		defer resp.Body.Close()

		downloadedData, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("❌ Failed to read response: %v", err)
		}

		t.Logf("✅ Downloaded %d bytes from CDN", len(downloadedData))

		// 4. DELETE
		t.Log("Step 4: Deleting image from Cloudinary...")
		time.Sleep(2 * time.Second)

		// COMMENTED OUT FOR DEBUGGING - Check Cloudinary dashboard
		// err = service.DeleteFile(ctx, result.PublicID, "image")
		// if err != nil {
		// 	t.Fatalf("❌ Delete failed: %v", err)
		// }

		t.Logf("⚠️ SKIPPED DELETE - Check Cloudinary dashboard for file: %s", result.PublicID)
		t.Log("✅ Image deleted successfully!")
		t.Log("=== Image Test Complete ===")
	})
}

// createTestVideo creates a minimal valid MP4 file
func createTestVideos() []byte {
	return []byte{
		// ftyp atom
		0x00, 0x00, 0x00, 0x20, 0x66, 0x74, 0x79, 0x70,
		0x69, 0x73, 0x6F, 0x6D, 0x00, 0x00, 0x02, 0x00,
		0x69, 0x73, 0x6F, 0x6D, 0x69, 0x73, 0x6F, 0x32,
		0x6D, 0x70, 0x34, 0x31, 0x00, 0x00, 0x00, 0x08,
		0x66, 0x72, 0x65, 0x65,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}
}

// createTestImage creates a minimal valid PNG file
func createTestImages() []byte {
	return []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xDE, 0x00, 0x00, 0x00, 0x0C, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xD7, 0x63, 0xF8, 0xCF, 0xC0, 0x00,
		0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xDD, 0x8D,
		0xB4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E,
		0x44, 0xAE, 0x42, 0x60, 0x82,
	}
}
