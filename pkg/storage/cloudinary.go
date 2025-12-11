package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// CloudinaryService handles file uploads to Cloudinary
type CloudinaryService struct {
	cld *cloudinary.Cloudinary
}

// UploadResult contains information about uploaded file
type UploadResult struct {
	PublicID     string
	URL          string
	SecureURL    string
	Format       string
	ResourceType string
	Size         int64
	Duration     int // for videos in seconds
	Width        int
	Height       int
}

// StreamingURLs contains different streaming formats
type StreamingURLs struct {
	HLS       string // HTTP Live Streaming (iOS, Safari)
	DASH      string // Dynamic Adaptive Streaming (Chrome, Firefox)
	MP4       string // Direct MP4 link
	PlayerURL string // Cloudinary video player URL
}

// NewCloudinaryService creates a new Cloudinary service
func NewCloudinaryService(cloudName, apiKey, apiSecret string) (*CloudinaryService, error) {
	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return nil, fmt.Errorf("cloudinary credentials are required")
	}

	cld, err := cloudinary.NewFromParams(cloudName, apiKey, apiSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Cloudinary: %w", err)
	}

	return &CloudinaryService{
		cld: cld,
	}, nil
}

// UploadVideo uploads a video file to Cloudinary
func (s *CloudinaryService) UploadVideo(ctx context.Context, file multipart.File, filename, folder string) (*UploadResult, error) {
	if file == nil {
		return nil, fmt.Errorf("file cannot be nil")
	}
	if filename == "" {
		return nil, fmt.Errorf("filename cannot be empty")
	}

	overwrite := false
	eagerAsync := true
	uploadParams := uploader.UploadParams{
		Folder:         folder,
		ResourceType:   "video",
		PublicID:       generatePublicID(filename),
		Overwrite:      &overwrite,
		EagerAsync:     &eagerAsync,
		Eager:          "sp_hd/m3u8",
		Transformation: "q_auto,f_auto",
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		return nil, fmt.Errorf("failed to upload video: %w", err)
	}

	return &UploadResult{
		PublicID:     result.PublicID,
		URL:          result.URL,
		SecureURL:    result.SecureURL,
		Format:       result.Format,
		ResourceType: result.ResourceType,
		Size:         int64(result.Bytes),
		Duration:     0,
		Width:        result.Width,
		Height:       result.Height,
	}, nil
}

// UploadDocument uploads a document (PDF, DOC, etc.) to Cloudinary
func (s *CloudinaryService) UploadDocument(ctx context.Context, file multipart.File, filename, folder string) (*UploadResult, error) {
	if file == nil {
		return nil, fmt.Errorf("file cannot be nil")
	}
	if filename == "" {
		return nil, fmt.Errorf("filename cannot be empty")
	}

	overwrite := false
	uploadParams := uploader.UploadParams{
		Folder:       folder,
		ResourceType: "raw",
		PublicID:     generatePublicID(filename),
		Overwrite:    &overwrite,
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		return nil, fmt.Errorf("failed to upload document: %w", err)
	}

	return &UploadResult{
		PublicID:     result.PublicID,
		URL:          result.URL,
		SecureURL:    result.SecureURL,
		Format:       result.Format,
		ResourceType: result.ResourceType,
		Size:         int64(result.Bytes),
	}, nil
}

// UploadImage uploads an image to Cloudinary
func (s *CloudinaryService) UploadImage(ctx context.Context, file multipart.File, filename, folder string) (*UploadResult, error) {
	if file == nil {
		return nil, fmt.Errorf("file cannot be nil")
	}
	if filename == "" {
		return nil, fmt.Errorf("filename cannot be empty")
	}

	overwrite := false
	uploadParams := uploader.UploadParams{
		Folder:         folder,
		ResourceType:   "image",
		PublicID:       generatePublicID(filename),
		Overwrite:      &overwrite,
		Transformation: "q_auto,f_auto",
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		return nil, fmt.Errorf("failed to upload image: %w", err)
	}

	return &UploadResult{
		PublicID:     result.PublicID,
		URL:          result.URL,
		SecureURL:    result.SecureURL,
		Format:       result.Format,
		ResourceType: result.ResourceType,
		Size:         int64(result.Bytes),
		Width:        result.Width,
		Height:       result.Height,
	}, nil
}

// DeleteFile deletes a file from Cloudinary
func (s *CloudinaryService) DeleteFile(ctx context.Context, publicID, resourceType string) error {
	if publicID == "" {
		return fmt.Errorf("publicID cannot be empty")
	}
	if resourceType == "" {
		resourceType = "image"
	}

	invalidate := true
	destroyParams := uploader.DestroyParams{
		PublicID:     publicID,
		ResourceType: resourceType,
		Invalidate:   &invalidate,
	}

	_, err := s.cld.Upload.Destroy(ctx, destroyParams)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// GetVideoStreamingURLs returns different streaming URLs for a video
func (s *CloudinaryService) GetVideoStreamingURLs(publicID string) (*StreamingURLs, error) {
	if publicID == "" {
		return nil, fmt.Errorf("publicID cannot be empty")
	}

	baseURL := fmt.Sprintf("https://res.cloudinary.com/%s/video/upload", s.cld.Config.Cloud.CloudName)

	return &StreamingURLs{
		// HLS streaming (adaptive bitrate)
		HLS: fmt.Sprintf("%s/sp_hd/%s.m3u8", baseURL, publicID),
		// DASH streaming
		DASH: fmt.Sprintf("%s/sp_hd/%s.mpd", baseURL, publicID),
		// Direct MP4 (fallback)
		MP4: fmt.Sprintf("%s/q_auto/%s.mp4", baseURL, publicID),
		// Cloudinary video player
		PlayerURL: fmt.Sprintf("https://player.cloudinary.com/embed/?cloud_name=%s&public_id=%s",
			s.cld.Config.Cloud.CloudName, publicID),
	}, nil
}

// GetSignedURL generates a URL for accessing the resource
// Note: This is a basic implementation. For production, use Cloudinary's signed URL features
func (s *CloudinaryService) GetSignedURL(publicID, resourceType string, expiryMinutes int) (string, error) {
	if publicID == "" {
		return "", fmt.Errorf("publicID cannot be empty")
	}
	if resourceType == "" {
		resourceType = "image"
	}

	// Generate basic URL without signature
	// For production: implement proper signed URLs with authentication
	url := fmt.Sprintf("https://res.cloudinary.com/%s/%s/upload/%s",
		s.cld.Config.Cloud.CloudName, resourceType, publicID)

	return url, nil
}

// GetThumbnailURL generates a thumbnail URL for a video
func (s *CloudinaryService) GetThumbnailURL(publicID string, width, height int) (string, error) {
	if publicID == "" {
		return "", fmt.Errorf("publicID cannot be empty")
	}
	if width <= 0 {
		width = 300
	}
	if height <= 0 {
		height = 200
	}

	return fmt.Sprintf("https://res.cloudinary.com/%s/video/upload/w_%d,h_%d,c_fill/%s.jpg",
		s.cld.Config.Cloud.CloudName, width, height, publicID), nil
}

// GetOptimizedImageURL generates an optimized image URL
func (s *CloudinaryService) GetOptimizedImageURL(publicID string, width int) (string, error) {
	if publicID == "" {
		return "", fmt.Errorf("publicID cannot be empty")
	}
	if width <= 0 {
		width = 800
	}

	return fmt.Sprintf("https://res.cloudinary.com/%s/image/upload/w_%d,q_auto,f_auto/%s",
		s.cld.Config.Cloud.CloudName, width, publicID), nil
}

// ValidateFileType checks if the file type is allowed
func ValidateFileType(filename string, allowedTypes []string) bool {
	if filename == "" || len(allowedTypes) == 0 {
		return false
	}

	ext := filepath.Ext(filename)
	for _, allowed := range allowedTypes {
		if ext == allowed {
			return true
		}
	}
	return false
}

// ValidateFileSize checks if file size is within limit
func ValidateFileSize(file multipart.File, maxSizeMB int64) (bool, error) {
	if file == nil {
		return false, fmt.Errorf("file cannot be nil")
	}
	if maxSizeMB <= 0 {
		return false, fmt.Errorf("maxSizeMB must be positive")
	}

	// Get file size
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return false, err
	}

	// Reset file pointer
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return false, err
	}

	maxBytes := maxSizeMB * 1024 * 1024
	return size <= maxBytes, nil
}

// generatePublicID creates a unique public ID for the file
func generatePublicID(filename string) string {
	ext := filepath.Ext(filename)
	name := filename[:len(filename)-len(ext)]
	timestamp := time.Now().Unix()
	return fmt.Sprintf("%s_%d", name, timestamp)
}

// Allowed file types
var (
	AllowedVideoTypes    = []string{".mp4", ".mov", ".avi", ".mkv", ".webm"}
	AllowedDocumentTypes = []string{".pdf", ".doc", ".docx", ".ppt", ".pptx"}
	AllowedImageTypes    = []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
)

// File size limits (in MB)
const (
	MaxVideoSizeMB    = 100
	MaxDocumentSizeMB = 10
	MaxImageSizeMB    = 10
)
