package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Jaga1999/lms-backend/internal/domain"
)

type mediaRepository struct {
	db *sql.DB
}

// NewMediaRepository creates a new media repository
func NewMediaRepository(db *sql.DB) *mediaRepository {
	return &mediaRepository{db: db}
}

func (r *mediaRepository) Create(ctx context.Context, media *domain.Media) error {
	query := `
		INSERT INTO media (lesson_id, type, public_id, url, secure_url, format, size, duration, width, height, thumbnail_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRowContext(ctx, query,
		media.LessonID,
		media.Type,
		media.PublicID,
		media.URL,
		media.SecureURL,
		media.Format,
		media.Size,
		media.Duration,
		media.Width,
		media.Height,
		media.ThumbnailURL,
	).Scan(&media.ID, &media.CreatedAt, &media.UpdatedAt)
}

func (r *mediaRepository) GetByID(ctx context.Context, id int) (*domain.Media, error) {
	query := `
		SELECT id, lesson_id, type, public_id, url, secure_url, format, size, 
		       duration, width, height, thumbnail_url, created_at, updated_at
		FROM media
		WHERE id = $1
	`

	var media domain.Media
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&media.ID,
		&media.LessonID,
		&media.Type,
		&media.PublicID,
		&media.URL,
		&media.SecureURL,
		&media.Format,
		&media.Size,
		&media.Duration,
		&media.Width,
		&media.Height,
		&media.ThumbnailURL,
		&media.CreatedAt,
		&media.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("media not found")
	}
	if err != nil {
		return nil, err
	}

	return &media, nil
}

func (r *mediaRepository) GetByLessonID(ctx context.Context, lessonID int) ([]*domain.Media, error) {
	query := `
		SELECT id, lesson_id, type, public_id, url, secure_url, format, size,
		       duration, width, height, thumbnail_url, created_at, updated_at
		FROM media
		WHERE lesson_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mediaList []*domain.Media
	for rows.Next() {
		var media domain.Media
		err := rows.Scan(
			&media.ID,
			&media.LessonID,
			&media.Type,
			&media.PublicID,
			&media.URL,
			&media.SecureURL,
			&media.Format,
			&media.Size,
			&media.Duration,
			&media.Width,
			&media.Height,
			&media.ThumbnailURL,
			&media.CreatedAt,
			&media.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		mediaList = append(mediaList, &media)
	}

	return mediaList, rows.Err()
}

func (r *mediaRepository) GetByPublicID(ctx context.Context, publicID string) (*domain.Media, error) {
	query := `
		SELECT id, lesson_id, type, public_id, url, secure_url, format, size,
		       duration, width, height, thumbnail_url, created_at, updated_at
		FROM media
		WHERE public_id = $1
	`

	var media domain.Media
	err := r.db.QueryRowContext(ctx, query, publicID).Scan(
		&media.ID,
		&media.LessonID,
		&media.Type,
		&media.PublicID,
		&media.URL,
		&media.SecureURL,
		&media.Format,
		&media.Size,
		&media.Duration,
		&media.Width,
		&media.Height,
		&media.ThumbnailURL,
		&media.CreatedAt,
		&media.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("media not found")
	}
	if err != nil {
		return nil, err
	}

	return &media, nil
}

func (r *mediaRepository) Update(ctx context.Context, media *domain.Media) error {
	query := `
		UPDATE media
		SET lesson_id = $1, type = $2, public_id = $3, url = $4, secure_url = $5,
		    format = $6, size = $7, duration = $8, width = $9, height = $10,
		    thumbnail_url = $11, updated_at = CURRENT_TIMESTAMP
		WHERE id = $12
	`

	_, err := r.db.ExecContext(ctx, query,
		media.LessonID,
		media.Type,
		media.PublicID,
		media.URL,
		media.SecureURL,
		media.Format,
		media.Size,
		media.Duration,
		media.Width,
		media.Height,
		media.ThumbnailURL,
		media.ID,
	)

	return err
}

func (r *mediaRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM media WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *mediaRepository) DeleteByLessonID(ctx context.Context, lessonID int) error {
	query := `DELETE FROM media WHERE lesson_id = $1`
	_, err := r.db.ExecContext(ctx, query, lessonID)
	return err
}

// Media Analytics Repository

type mediaAnalyticsRepository struct {
	db *sql.DB
}

// NewMediaAnalyticsRepository creates a new media analytics repository
func NewMediaAnalyticsRepository(db *sql.DB) *mediaAnalyticsRepository {
	return &mediaAnalyticsRepository{db: db}
}

func (r *mediaAnalyticsRepository) Upsert(ctx context.Context, analytics *domain.MediaAnalytics) error {
	query := `
		INSERT INTO media_analytics (media_id, user_id, watch_time, completion_rate, last_watched_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (media_id, user_id)
		DO UPDATE SET
			watch_time = $3,
			completion_rate = $4,
			last_watched_at = $5,
			completed_at = $6,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRowContext(ctx, query,
		analytics.MediaID,
		analytics.UserID,
		analytics.WatchTime,
		analytics.CompletionRate,
		analytics.LastWatchedAt,
		analytics.CompletedAt,
	).Scan(&analytics.ID, &analytics.CreatedAt, &analytics.UpdatedAt)
}

func (r *mediaAnalyticsRepository) GetByMediaAndUser(ctx context.Context, mediaID, userID int) (*domain.MediaAnalytics, error) {
	query := `
		SELECT id, media_id, user_id, watch_time, completion_rate, last_watched_at, completed_at, created_at, updated_at
		FROM media_analytics
		WHERE media_id = $1 AND user_id = $2
	`

	var analytics domain.MediaAnalytics
	var completedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, mediaID, userID).Scan(
		&analytics.ID,
		&analytics.MediaID,
		&analytics.UserID,
		&analytics.WatchTime,
		&analytics.CompletionRate,
		&analytics.LastWatchedAt,
		&completedAt,
		&analytics.CreatedAt,
		&analytics.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil // No analytics yet
	}
	if err != nil {
		return nil, err
	}

	if completedAt.Valid {
		analytics.CompletedAt = &completedAt.Time
	}

	return &analytics, nil
}

func (r *mediaAnalyticsRepository) GetByUser(ctx context.Context, userID int) ([]*domain.MediaAnalytics, error) {
	query := `
		SELECT id, media_id, user_id, watch_time, completion_rate, last_watched_at, completed_at, created_at, updated_at
		FROM media_analytics
		WHERE user_id = $1
		ORDER BY last_watched_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analyticsList []*domain.MediaAnalytics
	for rows.Next() {
		var analytics domain.MediaAnalytics
		var completedAt sql.NullTime

		err := rows.Scan(
			&analytics.ID,
			&analytics.MediaID,
			&analytics.UserID,
			&analytics.WatchTime,
			&analytics.CompletionRate,
			&analytics.LastWatchedAt,
			&completedAt,
			&analytics.CreatedAt,
			&analytics.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if completedAt.Valid {
			analytics.CompletedAt = &completedAt.Time
		}

		analyticsList = append(analyticsList, &analytics)
	}

	return analyticsList, rows.Err()
}

func (r *mediaAnalyticsRepository) GetByMedia(ctx context.Context, mediaID int) ([]*domain.MediaAnalytics, error) {
	query := `
		SELECT id, media_id, user_id, watch_time, completion_rate, last_watched_at, completed_at, created_at, updated_at
		FROM media_analytics
		WHERE media_id = $1
	`

	rows, err := r.db.QueryContext(ctx, query, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analyticsList []*domain.MediaAnalytics
	for rows.Next() {
		var analytics domain.MediaAnalytics
		var completedAt sql.NullTime

		err := rows.Scan(
			&analytics.ID,
			&analytics.MediaID,
			&analytics.UserID,
			&analytics.WatchTime,
			&analytics.CompletionRate,
			&analytics.LastWatchedAt,
			&completedAt,
			&analytics.CreatedAt,
			&analytics.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if completedAt.Valid {
			t := completedAt.Time
			analytics.CompletedAt = &t
		}

		analyticsList = append(analyticsList, &analytics)
	}

	return analyticsList, rows.Err()
}

func (r *mediaAnalyticsRepository) GetCompletionRate(ctx context.Context, mediaID int) (float64, error) {
	query := `
		SELECT AVG(completion_rate)
		FROM media_analytics
		WHERE media_id = $1
	`

	var avgRate sql.NullFloat64
	err := r.db.QueryRowContext(ctx, query, mediaID).Scan(&avgRate)
	if err != nil {
		return 0, err
	}

	if !avgRate.Valid {
		return 0, nil
	}

	return avgRate.Float64, nil
}
