package domain

import (
	"time"
)

// ContentType represents the type of lesson content
type ContentType string

const (
	ContentTypeVideo ContentType = "video"
	ContentTypeText  ContentType = "text"
	ContentTypeQuiz  ContentType = "quiz"
)

// Lesson represents a lesson within a course
type Lesson struct {
	ID          int64       `json:"id" db:"id"`
	CourseID    int64       `json:"course_id" db:"course_id" validate:"required"`
	Title       string      `json:"title" db:"title" validate:"required,min=3,max=200"`
	Description string      `json:"description" db:"description"`
	ContentType ContentType `json:"content_type" db:"content_type" validate:"required,oneof=video text quiz"`
	ContentURL  string      `json:"content_url" db:"content_url"`
	Duration    int         `json:"duration" db:"duration"` // Duration in minutes
	OrderIndex  int         `json:"order_index" db:"order_index" validate:"min=0"`
	IsFree      bool        `json:"is_free" db:"is_free"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
}

// CreateLessonRequest represents the request to create a new lesson
type CreateLessonRequest struct {
	CourseID    int64       `json:"course_id" validate:"required"`
	Title       string      `json:"title" validate:"required,min=3,max=200"`
	Description string      `json:"description"`
	ContentType ContentType `json:"content_type" validate:"required,oneof=video text quiz"`
	ContentURL  string      `json:"content_url" validate:"required"`
	Duration    int         `json:"duration" validate:"min=0"`
	OrderIndex  int         `json:"order_index" validate:"min=0"`
	IsFree      bool        `json:"is_free"`
}

// UpdateLessonRequest represents the request to update a lesson
type UpdateLessonRequest struct {
	Title       *string      `json:"title" validate:"omitempty,min=3,max=200"`
	Description *string      `json:"description"`
	ContentType *ContentType `json:"content_type" validate:"omitempty,oneof=video text quiz"`
	ContentURL  *string      `json:"content_url"`
	Duration    *int         `json:"duration" validate:"omitempty,min=0"`
	OrderIndex  *int         `json:"order_index" validate:"omitempty,min=0"`
	IsFree      *bool        `json:"is_free"`
}
