package domain

import (
	"time"
)

// Course represents a course in the LMS
type Course struct {
	ID                int64     `json:"id" db:"id"`
	Title             string    `json:"title" db:"title" validate:"required,min=3,max=200"`
	Description       string    `json:"description" db:"description" validate:"required,min=10"`
	InstructorID      int64     `json:"instructor_id" db:"instructor_id" validate:"required"`
	Instructor        *User     `json:"instructor,omitempty" db:"-"`
	IsPublished       bool      `json:"is_published" db:"is_published"`
	Duration          int       `json:"duration" db:"duration"` // Duration in minutes
	Level             string    `json:"level" db:"level" validate:"oneof=beginner intermediate advanced"`
	Category          string    `json:"category" db:"category" validate:"required"`
	ThumbnailURL      string    `json:"thumbnail_url" db:"thumbnail_url"`
	ThumbnailPublicID string    `json:"thumbnail_public_id" db:"thumbnail_public_id"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

// CreateCourseRequest represents the request to create a new course
type CreateCourseRequest struct {
	Title        string `json:"title" validate:"required,min=3,max=200"`
	Description  string `json:"description" validate:"required,min=10"`
	Duration     int    `json:"duration" validate:"min=0"`
	Level        string `json:"level" validate:"required,oneof=beginner intermediate advanced"`
	Category     string `json:"category" validate:"required"`
	ThumbnailURL string `json:"thumbnail_url"`
}

// UpdateCourseRequest represents the request to update a course
type UpdateCourseRequest struct {
	Title        *string `json:"title" validate:"omitempty,min=3,max=200"`
	Description  *string `json:"description" validate:"omitempty,min=10"`
	Duration     *int    `json:"duration" validate:"omitempty,min=0"`
	Level        *string `json:"level" validate:"omitempty,oneof=beginner intermediate advanced"`
	Category     *string `json:"category" validate:"omitempty"`
	ThumbnailURL *string `json:"thumbnail_url"`
	IsPublished  *bool   `json:"is_published"`
}

// ListCoursesRequest represents query parameters for listing courses
type ListCoursesRequest struct {
	PaginationRequest
	SortRequest

	// Filters
	Category     string `form:"category" json:"category"`
	Level        string `form:"level" json:"level"`
	InstructorID *int64 `form:"instructor_id" json:"instructor_id"`
	Published    *bool  `form:"published" json:"published"`

	// Search
	Search string `form:"search" json:"search"`
}

// Validate validates the list courses request
func (r *ListCoursesRequest) Validate() error {
	// Validate pagination
	r.PaginationRequest.Validate()

	// Validate sort fields
	allowedSortFields := []string{"title", "created_at", "updated_at", "duration"}
	if !r.SortRequest.Validate(allowedSortFields) {
		return ErrInvalidSortField
	}

	// Validate level if provided
	if r.Level != "" {
		validLevels := map[string]bool{"beginner": true, "intermediate": true, "advanced": true}
		if !validLevels[r.Level] {
			return ErrInvalidLevel
		}
	}

	// Validate search length
	if len(r.Search) > 0 && len(r.Search) < 2 {
		return ErrSearchTooShort
	}
	if len(r.Search) > 100 {
		return ErrSearchTooLong
	}

	return nil
}

// GetSortColumn returns the database column name for sorting
func (r *ListCoursesRequest) GetSortColumn() string {
	if r.SortBy == "" {
		return "created_at"
	}
	return r.SortBy
}

// GetSortDirection returns the sort direction
func (r *ListCoursesRequest) GetSortDirection() string {
	if r.SortOrder == "" {
		return "DESC"
	}
	if r.SortOrder == "asc" {
		return "ASC"
	}
	return "DESC"
}
