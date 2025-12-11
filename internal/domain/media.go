package domain

import "time"

// MediaType represents the type of media
type MediaType string

const (
	MediaTypeVideo    MediaType = "video"
	MediaTypeDocument MediaType = "document"
	MediaTypeImage    MediaType = "image"
)

// Media represents a media file attached to a lesson
type Media struct {
	ID           int       `json:"id"`
	LessonID     int       `json:"lesson_id"`
	Type         MediaType `json:"type"`
	PublicID     string    `json:"public_id"`
	URL          string    `json:"url"`
	SecureURL    string    `json:"secure_url"`
	Format       string    `json:"format"`
	Size         int64     `json:"size"`
	Duration     int       `json:"duration,omitempty"`      // For videos (in seconds)
	Width        int       `json:"width,omitempty"`         // For images/videos
	Height       int       `json:"height,omitempty"`        // For images/videos
	ThumbnailURL string    `json:"thumbnail_url,omitempty"` // For videos
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// StreamingInfo contains video streaming information
type StreamingInfo struct {
	HLS       string `json:"hls"`
	DASH      string `json:"dash"`
	MP4       string `json:"mp4"`
	PlayerURL string `json:"player_url"`
}

// MediaAnalytics represents analytics for media consumption
type MediaAnalytics struct {
	ID             int        `json:"id"`
	MediaID        int        `json:"media_id"`
	UserID         int        `json:"user_id"`
	WatchTime      int        `json:"watch_time"`      // Seconds watched
	CompletionRate float64    `json:"completion_rate"` // Percentage completed
	LastWatchedAt  time.Time  `json:"last_watched_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// TimeNow returns current time (helper for setting timestamps)
func TimeNow() time.Time {
	return time.Now()
}
