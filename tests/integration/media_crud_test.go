package integration

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/repository/postgres"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/pkg/storage"
	_ "github.com/lib/pq" // postgres driver
)

// TestMediaCRUD tests complete CRUD operations for media
func TestMediaCRUD(t *testing.T) {
	// Skip if no Cloudinary credentials
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		t.Skip("Skipping integration test: Cloudinary credentials not set")
	}

	// Initialize Cloudinary service
	cloudinaryService, err := storage.NewCloudinaryService(cloudName, apiKey, apiSecret)
	if err != nil {
		t.Fatalf("Failed to create Cloudinary service: %v", err)
	}

	// Connect to test database
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/lms_test?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	mediaRepo := postgres.NewMediaRepository(db)
	analyticsRepo := postgres.NewMediaAnalyticsRepository(db)

	// Initialize media service
	mediaService := service.NewMediaService(mediaRepo, analyticsRepo, cloudinaryService)

	ctx := context.Background()

	// Test data
	testLessonID := 1

	t.Run("Complete Video Lifecycle", func(t *testing.T) {
		// 1. CREATE - Upload Video
		t.Log("Step 1: Uploading test video...")

		videoData := createTestVideo()
		videoFile := &mockFile{Reader: bytes.NewReader(videoData)}

		uploadedVideo, err := mediaService.UploadVideo(ctx, videoFile, "test-video.mp4", testLessonID, "test/integration")
		if err != nil {
			t.Fatalf("Failed to upload video: %v", err)
		}

		t.Logf("✅ Video uploaded: ID=%d, PublicID=%s", uploadedVideo.ID, uploadedVideo.PublicID)

		// Verify video properties
		if uploadedVideo.ID == 0 {
			t.Error("Video ID should not be 0")
		}
		if uploadedVideo.PublicID == "" {
			t.Error("Video PublicID should not be empty")
		}
		if uploadedVideo.SecureURL == "" {
			t.Error("Video SecureURL should not be empty")
		}
		if uploadedVideo.ThumbnailURL == "" {
			t.Error("Video ThumbnailURL should not be empty")
		}

		// 2. READ - Get Media
		t.Log("Step 2: Retrieving uploaded video...")

		retrievedVideo, err := mediaService.GetMedia(ctx, uploadedVideo.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve video: %v", err)
		}

		t.Logf("✅ Video retrieved: %s", retrievedVideo.PublicID)

		if retrievedVideo.ID != uploadedVideo.ID {
			t.Errorf("Expected ID %d, got %d", uploadedVideo.ID, retrievedVideo.ID)
		}
		if retrievedVideo.PublicID != uploadedVideo.PublicID {
			t.Errorf("Expected PublicID %s, got %s", uploadedVideo.PublicID, retrievedVideo.PublicID)
		}

		// 3. READ - Get Streaming URLs
		t.Log("Step 3: Getting streaming URLs...")

		streamingInfo, err := mediaService.GetStreamingURLs(ctx, uploadedVideo.ID)
		if err != nil {
			t.Fatalf("Failed to get streaming URLs: %v", err)
		}

		t.Logf("✅ Streaming URLs retrieved")
		t.Logf("   HLS: %s", streamingInfo.HLS)
		t.Logf("   DASH: %s", streamingInfo.DASH)
		t.Logf("   MP4: %s", streamingInfo.MP4)

		if streamingInfo.HLS == "" {
			t.Error("HLS URL should not be empty")
		}
		if streamingInfo.DASH == "" {
			t.Error("DASH URL should not be empty")
		}
		if streamingInfo.MP4 == "" {
			t.Error("MP4 URL should not be empty")
		}

		// 4. TRACK - Track Progress
		t.Log("Step 4: Tracking watch progress...")

		testUserID := 1
		err = mediaService.TrackProgress(ctx, uploadedVideo.ID, testUserID, 60, 50.0)
		if err != nil {
			t.Fatalf("Failed to track progress: %v", err)
		}

		t.Log("✅ Progress tracked: 60s watched, 50% complete")

		// Verify progress
		progress, err := mediaService.GetUserProgress(ctx, uploadedVideo.ID, testUserID)
		if err != nil {
			t.Fatalf("Failed to get progress: %v", err)
		}

		if progress.WatchTime != 60 {
			t.Errorf("Expected watch time 60, got %d", progress.WatchTime)
		}
		if progress.CompletionRate != 50.0 {
			t.Errorf("Expected completion rate 50.0, got %f", progress.CompletionRate)
		}

		// 5. DELETE - Delete Media
		t.Log("Step 5: Deleting video...")

		time.Sleep(2 * time.Second) // Wait for Cloudinary to process

		err = mediaService.DeleteMedia(ctx, uploadedVideo.ID)
		if err != nil {
			t.Fatalf("Failed to delete video: %v", err)
		}

		t.Log("✅ Video deleted from Cloudinary and database")

		// Verify deletion
		_, err = mediaService.GetMedia(ctx, uploadedVideo.ID)
		if err == nil {
			t.Error("Expected error when retrieving deleted media")
		}

		t.Log("✅ Complete video lifecycle test passed!")
	})

	t.Run("Complete Image Lifecycle", func(t *testing.T) {
		// 1. CREATE - Upload Image
		t.Log("Step 1: Uploading test image...")

		imageData := createTestImage()
		imageFile := &mockFile{Reader: bytes.NewReader(imageData)}

		uploadedImage, err := mediaService.UploadImage(ctx, imageFile, "test-image.png", testLessonID, "test/integration")
		if err != nil {
			t.Fatalf("Failed to upload image: %v", err)
		}

		t.Logf("✅ Image uploaded: ID=%d, PublicID=%s", uploadedImage.ID, uploadedImage.PublicID)

		// Verify image properties
		if uploadedImage.ID == 0 {
			t.Error("Image ID should not be 0")
		}
		if uploadedImage.PublicID == "" {
			t.Error("Image PublicID should not be empty")
		}
		if uploadedImage.Width == 0 {
			t.Error("Image width should not be 0")
		}
		if uploadedImage.Height == 0 {
			t.Error("Image height should not be 0")
		}

		// 2. READ - Get Media
		t.Log("Step 2: Retrieving uploaded image...")

		retrievedImage, err := mediaService.GetMedia(ctx, uploadedImage.ID)
		if err != nil {
			t.Fatalf("Failed to retrieve image: %v", err)
		}

		t.Logf("✅ Image retrieved: %dx%d pixels", retrievedImage.Width, retrievedImage.Height)

		if retrievedImage.ID != uploadedImage.ID {
			t.Errorf("Expected ID %d, got %d", uploadedImage.ID, retrievedImage.ID)
		}

		// 3. READ - Get Lesson Media
		t.Log("Step 3: Getting all lesson media...")

		lessonMedia, err := mediaService.GetLessonMedia(ctx, testLessonID)
		if err != nil {
			t.Fatalf("Failed to get lesson media: %v", err)
		}

		t.Logf("✅ Found %d media items for lesson %d", len(lessonMedia), testLessonID)

		found := false
		for _, media := range lessonMedia {
			if media.ID == uploadedImage.ID {
				found = true
				break
			}
		}
		if !found {
			t.Error("Uploaded image not found in lesson media")
		}

		// 4. DELETE - Delete Media
		t.Log("Step 4: Deleting image...")

		time.Sleep(2 * time.Second) // Wait for Cloudinary to process

		err = mediaService.DeleteMedia(ctx, uploadedImage.ID)
		if err != nil {
			t.Fatalf("Failed to delete image: %v", err)
		}

		t.Log("✅ Image deleted from Cloudinary and database")

		// Verify deletion
		_, err = mediaService.GetMedia(ctx, uploadedImage.ID)
		if err == nil {
			t.Error("Expected error when retrieving deleted media")
		}

		t.Log("✅ Complete image lifecycle test passed!")
	})

	t.Run("Analytics Tracking", func(t *testing.T) {
		t.Log("Testing analytics tracking...")

		// Upload a test video
		videoData := createTestVideo()
		videoFile := &mockFile{Reader: bytes.NewReader(videoData)}

		video, err := mediaService.UploadVideo(ctx, videoFile, "analytics-test.mp4", testLessonID, "test/analytics")
		if err != nil {
			t.Fatalf("Failed to upload video: %v", err)
		}
		defer mediaService.DeleteMedia(ctx, video.ID)

		// Track progress for multiple users
		users := []struct {
			userID         int
			watchTime      int
			completionRate float64
		}{
			{1, 30, 25.0},
			{2, 60, 50.0},
			{3, 90, 75.0},
			{4, 120, 100.0},
		}

		for _, u := range users {
			err := mediaService.TrackProgress(ctx, video.ID, u.userID, u.watchTime, u.completionRate)
			if err != nil {
				t.Errorf("Failed to track progress for user %d: %v", u.userID, err)
			}
		}

		t.Log("✅ Tracked progress for 4 users")

		// Get analytics
		analytics, err := mediaService.GetMediaAnalytics(ctx, video.ID)
		if err != nil {
			t.Fatalf("Failed to get analytics: %v", err)
		}

		t.Logf("✅ Retrieved analytics for %d users", len(analytics))

		if len(analytics) != 4 {
			t.Errorf("Expected 4 analytics records, got %d", len(analytics))
		}

		// Verify completion tracking
		completedCount := 0
		for _, a := range analytics {
			if a.CompletedAt != nil {
				completedCount++
			}
		}

		if completedCount != 1 {
			t.Errorf("Expected 1 completed user (100%%), got %d", completedCount)
		}

		t.Log("✅ Analytics tracking test passed!")
	})
}

// createTestVideo creates a minimal valid MP4 file for testing
func createTestVideo() []byte {
	// Minimal MP4 file with ftyp and mdat atoms
	return []byte{
		// ftyp atom
		0x00, 0x00, 0x00, 0x20, 0x66, 0x74, 0x79, 0x70, // size + 'ftyp'
		0x69, 0x73, 0x6F, 0x6D, 0x00, 0x00, 0x02, 0x00, // isom version
		0x69, 0x73, 0x6F, 0x6D, 0x69, 0x73, 0x6F, 0x32, // compatible brands
		0x6D, 0x70, 0x34, 0x31, 0x00, 0x00, 0x00, 0x08, // mp41
		// mdat atom
		0x66, 0x72, 0x65, 0x65, // 'free'
		// Add some dummy data to make it larger
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}
}

// createTestImage creates a minimal valid PNG file for testing
func createTestImage() []byte {
	// Minimal 1x1 red pixel PNG
	return []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, // PNG signature
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52, // IHDR chunk
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, // 1x1 dimensions
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xDE, 0x00, 0x00, 0x00, 0x0C, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xD7, 0x63, 0xF8, 0xCF, 0xC0, 0x00, // IDAT chunk (red pixel)
		0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xDD, 0x8D,
		0xB4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, // IEND chunk
		0x44, 0xAE, 0x42, 0x60, 0x82,
	}
}
