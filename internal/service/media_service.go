package service

import (
	"context"
	"fmt"
	"mime/multipart"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/repository"
	"github.com/Jaga1999/lms-backend/pkg/storage"
)

// MediaService handles business logic for media operations
type MediaService struct {
	mediaRepo     repository.MediaRepository
	analyticsRepo repository.MediaAnalyticsRepository
	cloudinary    *storage.CloudinaryService
}

// NewMediaService creates a new media service
func NewMediaService(
	mediaRepo repository.MediaRepository,
	analyticsRepo repository.MediaAnalyticsRepository,
	cloudinary *storage.CloudinaryService,
) *MediaService {
	return &MediaService{
		mediaRepo:     mediaRepo,
		analyticsRepo: analyticsRepo,
		cloudinary:    cloudinary,
	}
}

// UploadVideo uploads a video file and creates media record
func (s *MediaService) UploadVideo(ctx context.Context, file multipart.File, filename string, lessonID int, folder string) (*domain.Media, error) {
	// Validate file type
	if !storage.ValidateFileType(filename, storage.AllowedVideoTypes) {
		return nil, fmt.Errorf("invalid video file type")
	}

	// Validate file size
	valid, err := storage.ValidateFileSize(file, storage.MaxVideoSizeMB)
	if err != nil {
		return nil, fmt.Errorf("failed to validate file size: %w", err)
	}
	if !valid {
		return nil, fmt.Errorf("file size exceeds maximum limit of %dMB", storage.MaxVideoSizeMB)
	}

	// Upload to Cloudinary
	result, err := s.cloudinary.UploadVideo(ctx, file, filename, folder)
	if err != nil {
		return nil, fmt.Errorf("failed to upload video: %w", err)
	}

	// Get thumbnail URL
	thumbnailURL, _ := s.cloudinary.GetThumbnailURL(result.PublicID, 320, 180)

	// Create media record
	media := &domain.Media{
		LessonID:     lessonID,
		Type:         domain.MediaTypeVideo,
		PublicID:     result.PublicID,
		URL:          result.URL,
		SecureURL:    result.SecureURL,
		Format:       result.Format,
		Size:         result.Size,
		Duration:     result.Duration,
		Width:        result.Width,
		Height:       result.Height,
		ThumbnailURL: thumbnailURL,
	}

	if err := s.mediaRepo.Create(ctx, media); err != nil {
		// Cleanup uploaded file if database insert fails
		s.cloudinary.DeleteFile(ctx, result.PublicID, "video")
		return nil, fmt.Errorf("failed to create media record: %w", err)
	}

	return media, nil
}

// UploadDocument uploads a document file and creates media record
func (s *MediaService) UploadDocument(ctx context.Context, file multipart.File, filename string, lessonID int, folder string) (*domain.Media, error) {
	// Validate file type
	if !storage.ValidateFileType(filename, storage.AllowedDocumentTypes) {
		return nil, fmt.Errorf("invalid document file type")
	}

	// Validate file size
	valid, err := storage.ValidateFileSize(file, storage.MaxDocumentSizeMB)
	if err != nil {
		return nil, fmt.Errorf("failed to validate file size: %w", err)
	}
	if !valid {
		return nil, fmt.Errorf("file size exceeds maximum limit of %dMB", storage.MaxDocumentSizeMB)
	}

	// Upload to Cloudinary
	result, err := s.cloudinary.UploadDocument(ctx, file, filename, folder)
	if err != nil {
		return nil, fmt.Errorf("failed to upload document: %w", err)
	}

	// Create media record
	media := &domain.Media{
		LessonID:  lessonID,
		Type:      domain.MediaTypeDocument,
		PublicID:  result.PublicID,
		URL:       result.URL,
		SecureURL: result.SecureURL,
		Format:    result.Format,
		Size:      result.Size,
	}

	if err := s.mediaRepo.Create(ctx, media); err != nil {
		// Cleanup uploaded file if database insert fails
		s.cloudinary.DeleteFile(ctx, result.PublicID, "raw")
		return nil, fmt.Errorf("failed to create media record: %w", err)
	}

	return media, nil
}

// UploadImage uploads an image file and creates media record
func (s *MediaService) UploadImage(ctx context.Context, file multipart.File, filename string, lessonID int, folder string) (*domain.Media, error) {
	// Validate file type
	if !storage.ValidateFileType(filename, storage.AllowedImageTypes) {
		return nil, fmt.Errorf("invalid image file type")
	}

	// Validate file size
	valid, err := storage.ValidateFileSize(file, storage.MaxImageSizeMB)
	if err != nil {
		return nil, fmt.Errorf("failed to validate file size: %w", err)
	}
	if !valid {
		return nil, fmt.Errorf("file size exceeds maximum limit of %dMB", storage.MaxImageSizeMB)
	}

	// Upload to Cloudinary
	result, err := s.cloudinary.UploadImage(ctx, file, filename, folder)
	if err != nil {
		return nil, fmt.Errorf("failed to upload image: %w", err)
	}

	// Create media record
	media := &domain.Media{
		LessonID:  lessonID,
		Type:      domain.MediaTypeImage,
		PublicID:  result.PublicID,
		URL:       result.URL,
		SecureURL: result.SecureURL,
		Format:    result.Format,
		Size:      result.Size,
		Width:     result.Width,
		Height:    result.Height,
	}

	if err := s.mediaRepo.Create(ctx, media); err != nil {
		// Cleanup uploaded file if database insert fails
		s.cloudinary.DeleteFile(ctx, result.PublicID, "image")
		return nil, fmt.Errorf("failed to create media record: %w", err)
	}

	return media, nil
}

// GetMedia retrieves media by ID
func (s *MediaService) GetMedia(ctx context.Context, id int) (*domain.Media, error) {
	return s.mediaRepo.GetByID(ctx, id)
}

// GetLessonMedia retrieves all media for a lesson
func (s *MediaService) GetLessonMedia(ctx context.Context, lessonID int) ([]*domain.Media, error) {
	return s.mediaRepo.GetByLessonID(ctx, lessonID)
}

// GetStreamingURLs returns streaming URLs for a video
func (s *MediaService) GetStreamingURLs(ctx context.Context, mediaID int) (*domain.StreamingInfo, error) {
	media, err := s.mediaRepo.GetByID(ctx, mediaID)
	if err != nil {
		return nil, fmt.Errorf("media not found: %w", err)
	}

	if media.Type != domain.MediaTypeVideo {
		return nil, fmt.Errorf("media is not a video")
	}

	urls, err := s.cloudinary.GetVideoStreamingURLs(media.PublicID)
	if err != nil {
		return nil, fmt.Errorf("failed to get streaming URLs: %w", err)
	}

	// Map to domain StreamingInfo
	streamingInfo := &domain.StreamingInfo{
		HLS:       urls.HLS,
		DASH:      urls.DASH,
		MP4:       urls.MP4,
		PlayerURL: urls.PlayerURL,
	}

	return streamingInfo, nil
}

// DeleteMedia deletes media and removes from cloud storage
func (s *MediaService) DeleteMedia(ctx context.Context, mediaID int) error {
	media, err := s.mediaRepo.GetByID(ctx, mediaID)
	if err != nil {
		return fmt.Errorf("media not found: %w", err)
	}

	// Determine resource type for Cloudinary
	resourceType := "image"
	switch media.Type {
	case domain.MediaTypeVideo:
		resourceType = "video"
	case domain.MediaTypeDocument:
		resourceType = "raw"
	}

	// Delete from Cloudinary
	if err := s.cloudinary.DeleteFile(ctx, media.PublicID, resourceType); err != nil {
		return fmt.Errorf("failed to delete from cloud storage: %w", err)
	}

	// Delete from database
	if err := s.mediaRepo.Delete(ctx, mediaID); err != nil {
		return fmt.Errorf("failed to delete media record: %w", err)
	}

	return nil
}

// TrackProgress tracks user's watch progress for a video
func (s *MediaService) TrackProgress(ctx context.Context, mediaID, userID int, watchTime int, completionRate float64) error {
	analytics := &domain.MediaAnalytics{
		MediaID:        mediaID,
		UserID:         userID,
		WatchTime:      watchTime,
		CompletionRate: completionRate,
	}

	// Mark as completed if completion rate >= 90%
	if completionRate >= 90.0 {
		now := domain.TimeNow()
		analytics.CompletedAt = &now
	}

	return s.analyticsRepo.Upsert(ctx, analytics)
}

// GetUserProgress gets user's progress for a media
func (s *MediaService) GetUserProgress(ctx context.Context, mediaID, userID int) (*domain.MediaAnalytics, error) {
	return s.analyticsRepo.GetByMediaAndUser(ctx, mediaID, userID)
}

// GetMediaAnalytics gets analytics for a specific media
func (s *MediaService) GetMediaAnalytics(ctx context.Context, mediaID int) ([]*domain.MediaAnalytics, error) {
	return s.analyticsRepo.GetByMedia(ctx, mediaID)
}
