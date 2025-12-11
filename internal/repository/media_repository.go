package repository

import (
	"context"

	"github.com/Jaga1999/lms-backend/internal/domain"
)

// MediaRepository defines the interface for media data access
type MediaRepository interface {
	// Create creates a new media record
	Create(ctx context.Context, media *domain.Media) error

	// GetByID retrieves a media by ID
	GetByID(ctx context.Context, id int) (*domain.Media, error)

	// GetByLessonID retrieves all media for a lesson
	GetByLessonID(ctx context.Context, lessonID int) ([]*domain.Media, error)

	// GetByPublicID retrieves a media by Cloudinary public ID
	GetByPublicID(ctx context.Context, publicID string) (*domain.Media, error)

	// Update updates a media record
	Update(ctx context.Context, media *domain.Media) error

	// Delete deletes a media record
	Delete(ctx context.Context, id int) error

	// DeleteByLessonID deletes all media for a lesson
	DeleteByLessonID(ctx context.Context, lessonID int) error
}

// MediaAnalyticsRepository defines the interface for media analytics data access
type MediaAnalyticsRepository interface {
	// Create creates or updates analytics record
	Upsert(ctx context.Context, analytics *domain.MediaAnalytics) error

	// GetByMediaAndUser retrieves analytics for a specific media and user
	GetByMediaAndUser(ctx context.Context, mediaID, userID int) (*domain.MediaAnalytics, error)

	// GetByUser retrieves all analytics for a user
	GetByUser(ctx context.Context, userID int) ([]*domain.MediaAnalytics, error)

	// GetByMedia retrieves all analytics for a media
	GetByMedia(ctx context.Context, mediaID int) ([]*domain.MediaAnalytics, error)

	// GetCompletionRate gets average completion rate for a media
	GetCompletionRate(ctx context.Context, mediaID int) (float64, error)
}
