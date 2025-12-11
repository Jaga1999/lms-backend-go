package domain

import (
	"time"
)

// Progress represents a student's progress on a specific lesson
type Progress struct {
	ID           int64      `json:"id" db:"id"`
	StudentID    int64      `json:"student_id" db:"student_id" validate:"required"`
	LessonID     int64      `json:"lesson_id" db:"lesson_id" validate:"required"`
	EnrollmentID int64      `json:"enrollment_id" db:"enrollment_id" validate:"required"`
	IsCompleted  bool       `json:"is_completed" db:"is_completed"`
	CompletedAt  *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	TimeSpent    int        `json:"time_spent" db:"time_spent"`       // Time spent in seconds
	LastPosition int        `json:"last_position" db:"last_position"` // Last position in video/content
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// UpdateProgressRequest represents the request to update lesson progress
type UpdateProgressRequest struct {
	LessonID     int64 `json:"lesson_id" validate:"required"`
	IsCompleted  bool  `json:"is_completed"`
	TimeSpent    int   `json:"time_spent" validate:"min=0"`
	LastPosition int   `json:"last_position" validate:"min=0"`
}
