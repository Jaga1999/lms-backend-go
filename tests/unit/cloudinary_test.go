package unit

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/Jaga1999/lms-backend/pkg/storage"
)

// mockFile implements multipart.File interface for testing
type mockFile struct {
	*bytes.Reader
	closed bool
}

func newMockFile(data []byte) *mockFile {
	return &mockFile{
		Reader: bytes.NewReader(data),
		closed: false,
	}
}

func (m *mockFile) Close() error {
	m.closed = true
	return nil
}

func TestNewCloudinaryService(t *testing.T) {
	tests := []struct {
		name      string
		cloudName string
		apiKey    string
		apiSecret string
		wantErr   bool
	}{
		{
			name:      "Valid credentials",
			cloudName: "test-cloud",
			apiKey:    "test-key",
			apiSecret: "test-secret",
			wantErr:   false,
		},
		{
			name:      "Empty cloud name",
			cloudName: "",
			apiKey:    "test-key",
			apiSecret: "test-secret",
			wantErr:   true,
		},
		{
			name:      "Empty API key",
			cloudName: "test-cloud",
			apiKey:    "",
			apiSecret: "test-secret",
			wantErr:   true,
		},
		{
			name:      "Empty API secret",
			cloudName: "test-cloud",
			apiKey:    "test-key",
			apiSecret: "",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := storage.NewCloudinaryService(tt.cloudName, tt.apiKey, tt.apiSecret)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewCloudinaryService() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateFileType(t *testing.T) {
	tests := []struct {
		name         string
		filename     string
		allowedTypes []string
		want         bool
	}{
		{
			name:         "Valid video file",
			filename:     "video.mp4",
			allowedTypes: storage.AllowedVideoTypes,
			want:         true,
		},
		{
			name:         "Invalid video file",
			filename:     "video.txt",
			allowedTypes: storage.AllowedVideoTypes,
			want:         false,
		},
		{
			name:         "Valid PDF",
			filename:     "document.pdf",
			allowedTypes: storage.AllowedDocumentTypes,
			want:         true,
		},
		{
			name:         "Valid image",
			filename:     "image.jpg",
			allowedTypes: storage.AllowedImageTypes,
			want:         true,
		},
		{
			name:         "Empty filename",
			filename:     "",
			allowedTypes: storage.AllowedVideoTypes,
			want:         false,
		},
		{
			name:         "Empty allowed types",
			filename:     "video.mp4",
			allowedTypes: []string{},
			want:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := storage.ValidateFileType(tt.filename, tt.allowedTypes); got != tt.want {
				t.Errorf("ValidateFileType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateFileSize(t *testing.T) {
	tests := []struct {
		name      string
		fileSize  int64
		maxSizeMB int64
		want      bool
		wantErr   bool
	}{
		{
			name:      "File within limit",
			fileSize:  5 * 1024 * 1024, // 5MB
			maxSizeMB: 10,
			want:      true,
			wantErr:   false,
		},
		{
			name:      "File exceeds limit",
			fileSize:  15 * 1024 * 1024, // 15MB
			maxSizeMB: 10,
			want:      false,
			wantErr:   false,
		},
		{
			name:      "File exactly at limit",
			fileSize:  10 * 1024 * 1024, // 10MB
			maxSizeMB: 10,
			want:      true,
			wantErr:   false,
		},
		{
			name:      "Invalid max size",
			fileSize:  5 * 1024 * 1024,
			maxSizeMB: 0,
			want:      false,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock file with specified size
			data := make([]byte, tt.fileSize)
			file := newMockFile(data)

			got, err := storage.ValidateFileSize(file, tt.maxSizeMB)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateFileSize() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ValidateFileSize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidateFileSize_NilFile(t *testing.T) {
	_, err := storage.ValidateFileSize(nil, 10)
	if err == nil {
		t.Error("ValidateFileSize() with nil file should return error")
	}
}

func TestGetVideoStreamingURLs(t *testing.T) {
	service, err := storage.NewCloudinaryService("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	tests := []struct {
		name     string
		publicID string
		wantErr  bool
	}{
		{
			name:     "Valid public ID",
			publicID: "courses/lesson1/video",
			wantErr:  false,
		},
		{
			name:     "Empty public ID",
			publicID: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			urls, err := service.GetVideoStreamingURLs(tt.publicID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetVideoStreamingURLs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if urls == nil {
					t.Error("GetVideoStreamingURLs() returned nil URLs")
					return
				}

				// Check that all URLs are generated
				if urls.HLS == "" {
					t.Error("HLS URL is empty")
				}
				if urls.DASH == "" {
					t.Error("DASH URL is empty")
				}
				if urls.MP4 == "" {
					t.Error("MP4 URL is empty")
				}
				if urls.PlayerURL == "" {
					t.Error("PlayerURL is empty")
				}

				// Check URL format
				if !strings.Contains(urls.HLS, ".m3u8") {
					t.Error("HLS URL should contain .m3u8")
				}
				if !strings.Contains(urls.DASH, ".mpd") {
					t.Error("DASH URL should contain .mpd")
				}
				if !strings.Contains(urls.MP4, ".mp4") {
					t.Error("MP4 URL should contain .mp4")
				}

				// Check adaptive bitrate streaming profile
				if !strings.Contains(urls.HLS, "sp_hd") {
					t.Error("HLS URL should contain streaming profile (sp_hd) for adaptive bitrate")
				}
				if !strings.Contains(urls.DASH, "sp_hd") {
					t.Error("DASH URL should contain streaming profile (sp_hd) for adaptive bitrate")
				}
			}
		})
	}
}

func TestGetThumbnailURL(t *testing.T) {
	service, err := storage.NewCloudinaryService("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	tests := []struct {
		name     string
		publicID string
		width    int
		height   int
		wantErr  bool
	}{
		{
			name:     "Valid dimensions",
			publicID: "video123",
			width:    300,
			height:   200,
			wantErr:  false,
		},
		{
			name:     "Empty public ID",
			publicID: "",
			width:    300,
			height:   200,
			wantErr:  true,
		},
		{
			name:     "Zero width (should use default)",
			publicID: "video123",
			width:    0,
			height:   200,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := service.GetThumbnailURL(tt.publicID, tt.width, tt.height)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetThumbnailURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if url == "" {
					t.Error("GetThumbnailURL() returned empty URL")
				}
				if !strings.Contains(url, ".jpg") {
					t.Error("Thumbnail URL should contain .jpg")
				}
			}
		})
	}
}

func TestGetOptimizedImageURL(t *testing.T) {
	service, err := storage.NewCloudinaryService("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	tests := []struct {
		name     string
		publicID string
		width    int
		wantErr  bool
	}{
		{
			name:     "Valid width",
			publicID: "image123",
			width:    800,
			wantErr:  false,
		},
		{
			name:     "Empty public ID",
			publicID: "",
			width:    800,
			wantErr:  true,
		},
		{
			name:     "Zero width (should use default)",
			publicID: "image123",
			width:    0,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := service.GetOptimizedImageURL(tt.publicID, tt.width)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetOptimizedImageURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if url == "" {
					t.Error("GetOptimizedImageURL() returned empty URL")
				}
				if !strings.Contains(url, "q_auto") {
					t.Error("Optimized URL should contain q_auto")
				}
				if !strings.Contains(url, "f_auto") {
					t.Error("Optimized URL should contain f_auto")
				}
			}
		})
	}
}

func TestUploadMethods_NilFile(t *testing.T) {
	service, err := storage.NewCloudinaryService("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	t.Run("UploadVideo with nil file", func(t *testing.T) {
		_, err := service.UploadVideo(context.TODO(), nil, "video.mp4", "folder")
		if err == nil {
			t.Error("UploadVideo() with nil file should return error")
		}
	})

	t.Run("UploadDocument with nil file", func(t *testing.T) {
		_, err := service.UploadDocument(context.TODO(), nil, "doc.pdf", "folder")
		if err == nil {
			t.Error("UploadDocument() with nil file should return error")
		}
	})

	t.Run("UploadImage with nil file", func(t *testing.T) {
		_, err := service.UploadImage(context.TODO(), nil, "image.jpg", "folder")
		if err == nil {
			t.Error("UploadImage() with nil file should return error")
		}
	})
}

func TestUploadMethods_EmptyFilename(t *testing.T) {
	service, err := storage.NewCloudinaryService("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	file := newMockFile([]byte("test data"))

	t.Run("UploadVideo with empty filename", func(t *testing.T) {
		_, err := service.UploadVideo(context.TODO(), file, "", "folder")
		if err == nil {
			t.Error("UploadVideo() with empty filename should return error")
		}
	})

	t.Run("UploadDocument with empty filename", func(t *testing.T) {
		_, err := service.UploadDocument(context.TODO(), file, "", "folder")
		if err == nil {
			t.Error("UploadDocument() with empty filename should return error")
		}
	})

	t.Run("UploadImage with empty filename", func(t *testing.T) {
		_, err := service.UploadImage(context.TODO(), file, "", "folder")
		if err == nil {
			t.Error("UploadImage() with empty filename should return error")
		}
	})
}

func TestDeleteFile_EmptyPublicID(t *testing.T) {
	service, err := storage.NewCloudinaryService("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	err = service.DeleteFile(context.TODO(), "", "video")
	if err == nil {
		t.Error("DeleteFile() with empty publicID should return error")
	}
}

func TestGetSignedURL(t *testing.T) {
	service, err := storage.NewCloudinaryService("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	tests := []struct {
		name          string
		publicID      string
		resourceType  string
		expiryMinutes int
		wantErr       bool
	}{
		{
			name:          "Valid parameters",
			publicID:      "video123",
			resourceType:  "video",
			expiryMinutes: 60,
			wantErr:       false,
		},
		{
			name:          "Empty public ID",
			publicID:      "",
			resourceType:  "video",
			expiryMinutes: 60,
			wantErr:       true,
		},
		{
			name:          "Zero expiry (should work)",
			publicID:      "video123",
			resourceType:  "video",
			expiryMinutes: 0,
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := service.GetSignedURL(tt.publicID, tt.resourceType, tt.expiryMinutes)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetSignedURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && url == "" {
				t.Error("GetSignedURL() returned empty URL")
			}
		})
	}
}
