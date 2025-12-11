package cloudinary

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/Jaga1999/lms-backend/pkg/logger"
	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"go.uber.org/zap"
)

// CloudinaryService handles media uploads to Cloudinary
type CloudinaryService struct {
	cld    *cloudinary.Cloudinary
	folder string
}

// File size limits (in bytes)
const (
	MaxVideoSize    = 500 * 1024 * 1024 // 500MB
	MaxDocumentSize = 50 * 1024 * 1024  // 50MB
	MaxImageSize    = 10 * 1024 * 1024  // 10MB
)

// Supported file types
var (
	VideoFormats    = []string{".mp4", ".mov", ".avi", ".mkv", ".webm"}
	DocumentFormats = []string{".pdf", ".docx", ".pptx", ".txt", ".doc", ".ppt"}
	ImageFormats    = []string{".jpg", ".jpeg", ".png", ".webp", ".gif"}
)

// UploadResult contains the upload response
type UploadResult struct {
	PublicID  string `json:"public_id"`
	URL       string `json:"url"`
	SecureURL string `json:"secure_url"`
	Format    string `json:"format"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Duration  int    `json:"duration,omitempty"` // For videos (seconds)
	Bytes     int64  `json:"bytes"`
}

// NewCloudinaryService creates a new Cloudinary service
func NewCloudinaryService(cloudName, apiKey, apiSecret, folder string) (*CloudinaryService, error) {
	cld, err := cloudinary.NewFromParams(cloudName, apiKey, apiSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Cloudinary: %w", err)
	}

	return &CloudinaryService{
		cld:    cld,
		folder: folder,
	}, nil
}

// UploadVideo uploads a video file
func (s *CloudinaryService) UploadVideo(ctx context.Context, file multipart.File, filename string) (*UploadResult, error) {
	// Validate file type
	ext := strings.ToLower(filepath.Ext(filename))
	if !contains(VideoFormats, ext) {
		return nil, fmt.Errorf("unsupported video format: %s", ext)
	}

	// Upload to Cloudinary
	uploadParams := uploader.UploadParams{
		Folder:       fmt.Sprintf("%s/videos", s.folder),
		ResourceType: "video",
		Format:       "mp4", // Auto-transcode to MP4
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		logger.Error("Failed to upload video", zap.Error(err))
		return nil, fmt.Errorf("failed to upload video: %w", err)
	}

	logger.Info("Video uploaded successfully",
		zap.String("public_id", result.PublicID),
		zap.String("url", result.SecureURL),
	)

	return &UploadResult{
		PublicID:  result.PublicID,
		URL:       result.URL,
		SecureURL: result.SecureURL,
		Format:    result.Format,
		Width:     result.Width,
		Height:    result.Height,
		Bytes:     int64(result.Bytes),
	}, nil
}

// UploadDocument uploads a document file
func (s *CloudinaryService) UploadDocument(ctx context.Context, file multipart.File, filename string) (*UploadResult, error) {
	// Validate file type
	ext := strings.ToLower(filepath.Ext(filename))
	if !contains(DocumentFormats, ext) {
		return nil, fmt.Errorf("unsupported document format: %s", ext)
	}

	// Upload to Cloudinary
	uploadParams := uploader.UploadParams{
		Folder:       fmt.Sprintf("%s/documents", s.folder),
		ResourceType: "raw", // For non-image/video files
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		logger.Error("Failed to upload document", zap.Error(err))
		return nil, fmt.Errorf("failed to upload document: %w", err)
	}

	logger.Info("Document uploaded successfully",
		zap.String("public_id", result.PublicID),
		zap.String("url", result.SecureURL),
	)

	return &UploadResult{
		PublicID:  result.PublicID,
		URL:       result.URL,
		SecureURL: result.SecureURL,
		Format:    result.Format,
		Bytes:     int64(result.Bytes),
	}, nil
}

// UploadImage uploads an image file
func (s *CloudinaryService) UploadImage(ctx context.Context, file multipart.File, filename string) (*UploadResult, error) {
	// Validate file type
	ext := strings.ToLower(filepath.Ext(filename))
	if !contains(ImageFormats, ext) {
		return nil, fmt.Errorf("unsupported image format: %s", ext)
	}

	// Upload to Cloudinary
	uploadParams := uploader.UploadParams{
		Folder:       fmt.Sprintf("%s/images", s.folder),
		ResourceType: "image",
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		logger.Error("Failed to upload image", zap.Error(err))
		return nil, fmt.Errorf("failed to upload image: %w", err)
	}

	logger.Info("Image uploaded successfully",
		zap.String("public_id", result.PublicID),
		zap.String("url", result.SecureURL),
	)

	return &UploadResult{
		PublicID:  result.PublicID,
		URL:       result.URL,
		SecureURL: result.SecureURL,
		Format:    result.Format,
		Width:     result.Width,
		Height:    result.Height,
		Bytes:     int64(result.Bytes),
	}, nil
}

// DeleteMedia deletes a media file from Cloudinary
func (s *CloudinaryService) DeleteMedia(ctx context.Context, publicID, resourceType string) error {
	destroyParams := uploader.DestroyParams{
		PublicID:     publicID,
		ResourceType: resourceType,
	}

	result, err := s.cld.Upload.Destroy(ctx, destroyParams)
	if err != nil {
		logger.Error("Failed to delete media", zap.Error(err), zap.String("public_id", publicID))
		return fmt.Errorf("failed to delete media: %w", err)
	}

	logger.Info("Media deleted successfully",
		zap.String("public_id", publicID),
		zap.String("result", result.Result),
	)

	return nil
}

// ValidateFileSize validates file size based on type
func ValidateFileSize(file multipart.File, filename string) error {
	// Get file size
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return fmt.Errorf("failed to get file size: %w", err)
	}

	// Reset file pointer
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("failed to reset file pointer: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(filename))

	// Check size limits
	if contains(VideoFormats, ext) && size > MaxVideoSize {
		return fmt.Errorf("video file too large: %d bytes (max: %d bytes)", size, MaxVideoSize)
	}

	if contains(DocumentFormats, ext) && size > MaxDocumentSize {
		return fmt.Errorf("document file too large: %d bytes (max: %d bytes)", size, MaxDocumentSize)
	}

	if contains(ImageFormats, ext) && size > MaxImageSize {
		return fmt.Errorf("image file too large: %d bytes (max: %d bytes)", size, MaxImageSize)
	}

	return nil
}

// Helper function to check if slice contains string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
