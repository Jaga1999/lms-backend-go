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
	_ "github.com/lib/pq" // postgres driver
)

// TestMediaOperations tests the complete lifecycle of media files
// This test requires valid Cloudinary credentials in environment variables
func TestMediaOperations(t *testing.T) {
	// Skip if no Cloudinary credentials
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		t.Skip("Skipping integration test: Cloudinary credentials not set")
	}

	// Initialize service
	service, err := storage.NewCloudinaryService(cloudName, apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create Cloudinary service: %v", err)
	}

	ctx := context.Background()

	t.Run("Image Upload, Download, and Delete", func(t *testing.T) {
		// Create a test image (1x1 red pixel PNG)
		imageData := []byte{
			0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D,
			0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
			0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xDE, 0x00, 0x00, 0x00,
			0x0C, 0x49, 0x44, 0x41, 0x54, 0x08, 0xD7, 0x63, 0xF8, 0xCF, 0xC0, 0x00,
			0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xDD, 0x8D, 0xB4, 0x00, 0x00, 0x00,
			0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
		}

		file := &mockFile{Reader: bytes.NewReader(imageData)}

		// 1. Upload Image
		t.Log("Uploading test image...")
		result, err := service.UploadImage(ctx, file, "test-image.png", "test/integration")
		if err != nil {
			t.Fatalf("Failed to upload image: %v", err)
		}

		t.Logf("Image uploaded successfully: %s", result.PublicID)
		t.Logf("URL: %s", result.SecureURL)

		// Verify upload result
		if result.PublicID == "" {
			t.Error("PublicID is empty")
		}
		if result.SecureURL == "" {
			t.Error("SecureURL is empty")
		}
		if result.Format != "png" {
			t.Errorf("Expected format 'png', got '%s'", result.Format)
		}

		// 2. Download Image
		t.Log("Downloading uploaded image...")
		resp, err := http.Get(result.SecureURL)
		if err != nil {
			t.Fatalf("Failed to download image: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		downloadedData, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("Failed to read downloaded image: %v", err)
		}

		if len(downloadedData) == 0 {
			t.Error("Downloaded image is empty")
		}
		t.Logf("Downloaded %d bytes", len(downloadedData))

		// 3. Get Optimized URL
		t.Log("Getting optimized image URL...")
		optimizedURL, err := service.GetOptimizedImageURL(result.PublicID, 400)
		if err != nil {
			t.Fatalf("Failed to get optimized URL: %v", err)
		}
		t.Logf("Optimized URL: %s", optimizedURL)

		// 4. Replace Image (upload with same name)
		t.Log("Replacing image...")
		newImageData := bytes.Repeat(imageData, 2) // Slightly different image
		newFile := &mockFile{Reader: bytes.NewReader(newImageData)}

		replaceResult, err := service.UploadImage(ctx, newFile, "test-image.png", "test/integration")
		if err != nil {
			t.Fatalf("Failed to replace image: %v", err)
		}
		t.Logf("Image replaced: %s", replaceResult.PublicID)

		// 5. Delete Image
		t.Log("Deleting image...")
		time.Sleep(2 * time.Second) // Wait for Cloudinary to process
		err = service.DeleteFile(ctx, result.PublicID, "image")
		if err != nil {
			t.Errorf("Failed to delete image: %v", err)
		}

		// Clean up replacement if different
		if replaceResult.PublicID != result.PublicID {
			service.DeleteFile(ctx, replaceResult.PublicID, "image")
		}

		t.Log("✅ Image lifecycle test completed successfully")
	})

	t.Run("Video Upload and Streaming", func(t *testing.T) {
		// Create a minimal valid MP4 file (just headers, won't play but will upload)
		videoData := []byte{
			0x00, 0x00, 0x00, 0x20, 0x66, 0x74, 0x79, 0x70, 0x69, 0x73, 0x6F, 0x6D,
			0x00, 0x00, 0x02, 0x00, 0x69, 0x73, 0x6F, 0x6D, 0x69, 0x73, 0x6F, 0x32,
			0x6D, 0x70, 0x34, 0x31, 0x00, 0x00, 0x00, 0x08, 0x66, 0x72, 0x65, 0x65,
		}

		file := &mockFile{Reader: bytes.NewReader(videoData)}

		// 1. Upload Video
		t.Log("Uploading test video...")
		result, err := service.UploadVideo(ctx, file, "test-video.mp4", "test/integration")
		if err != nil {
			t.Fatalf("Failed to upload video: %v", err)
		}

		t.Logf("Video uploaded successfully: %s", result.PublicID)
		t.Logf("URL: %s", result.SecureURL)

		// Verify upload result
		if result.PublicID == "" {
			t.Error("PublicID is empty")
		}
		if result.SecureURL == "" {
			t.Error("SecureURL is empty")
		}

		// 2. Get Streaming URLs
		t.Log("Getting streaming URLs...")
		streamURLs, err := service.GetVideoStreamingURLs(result.PublicID)
		if err != nil {
			t.Fatalf("Failed to get streaming URLs: %v", err)
		}

		t.Logf("HLS URL: %s", streamURLs.HLS)
		t.Logf("DASH URL: %s", streamURLs.DASH)
		t.Logf("MP4 URL: %s", streamURLs.MP4)
		t.Logf("Player URL: %s", streamURLs.PlayerURL)

		// Verify streaming URLs
		if streamURLs.HLS == "" {
			t.Error("HLS URL is empty")
		}
		if streamURLs.DASH == "" {
			t.Error("DASH URL is empty")
		}
		if streamURLs.MP4 == "" {
			t.Error("MP4 URL is empty")
		}
		if streamURLs.PlayerURL == "" {
			t.Error("PlayerURL is empty")
		}

		// Verify adaptive bitrate streaming URLs contain quality profiles
		t.Log("Verifying adaptive bitrate streaming...")
		if !bytes.Contains([]byte(streamURLs.HLS), []byte("sp_hd")) {
			t.Error("HLS URL should contain streaming profile (sp_hd) for adaptive bitrate")
		}
		if !bytes.Contains([]byte(streamURLs.DASH), []byte("sp_hd")) {
			t.Error("DASH URL should contain streaming profile (sp_hd) for adaptive bitrate")
		}
		t.Log("✅ Adaptive bitrate URLs verified")

		// 3. Get Thumbnail
		t.Log("Getting video thumbnail...")
		thumbnailURL, err := service.GetThumbnailURL(result.PublicID, 320, 180)
		if err != nil {
			t.Fatalf("Failed to get thumbnail URL: %v", err)
		}
		t.Logf("Thumbnail URL: %s", thumbnailURL)

		// 4. Get Signed URL
		t.Log("Getting signed URL...")
		signedURL, err := service.GetSignedURL(result.PublicID, "video", 60)
		if err != nil {
			t.Fatalf("Failed to get signed URL: %v", err)
		}
		t.Logf("Signed URL: %s", signedURL)

		// 5. Download Video
		t.Log("Downloading video...")
		resp, err := http.Get(result.SecureURL)
		if err != nil {
			t.Fatalf("Failed to download video: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		downloadedData, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("Failed to read downloaded video: %v", err)
		}

		if len(downloadedData) == 0 {
			t.Error("Downloaded video is empty")
		}
		t.Logf("Downloaded %d bytes", len(downloadedData))

		// 6. Delete Video
		t.Log("Deleting video...")
		time.Sleep(2 * time.Second) // Wait for Cloudinary to process
		err = service.DeleteFile(ctx, result.PublicID, "video")
		if err != nil {
			t.Errorf("Failed to delete video: %v", err)
		}

		t.Log("✅ Video lifecycle test completed successfully")
	})

	t.Run("Document Upload and Delete", func(t *testing.T) {
		// Create a minimal PDF
		pdfData := []byte("%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj 2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj 3 0 obj<</Type/Page/MediaBox[0 0 612 792]/Parent 2 0 R/Resources<<>>>>endobj\nxref\n0 4\n0000000000 65535 f\n0000000009 00000 n\n0000000056 00000 n\n0000000115 00000 n\ntrailer<</Size 4/Root 1 0 R>>\nstartxref\n210\n%%EOF")

		file := &mockFile{Reader: bytes.NewReader(pdfData)}

		// 1. Upload Document
		t.Log("Uploading test PDF...")
		result, err := service.UploadDocument(ctx, file, "test-doc.pdf", "test/integration")
		if err != nil {
			t.Fatalf("Failed to upload document: %v", err)
		}

		t.Logf("Document uploaded successfully: %s", result.PublicID)
		t.Logf("URL: %s", result.SecureURL)

		// 2. Download Document
		t.Log("Downloading document...")
		resp, err := http.Get(result.SecureURL)
		if err != nil {
			t.Fatalf("Failed to download document: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		downloadedData, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("Failed to read downloaded document: %v", err)
		}

		if len(downloadedData) == 0 {
			t.Error("Downloaded document is empty")
		}
		t.Logf("Downloaded %d bytes", len(downloadedData))

		// 3. Delete Document
		t.Log("Deleting document...")
		time.Sleep(2 * time.Second) // Wait for Cloudinary to process
		err = service.DeleteFile(ctx, result.PublicID, "raw")
		if err != nil {
			t.Errorf("Failed to delete document: %v", err)
		}

		t.Log("✅ Document lifecycle test completed successfully")
	})
}
