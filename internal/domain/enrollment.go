package domain

import (
	"time"
)

// Enrollment represents a student's enrollment in a course
type Enrollment struct {
	ID              int64      `json:"id" db:"id"`
	StudentID       int64      `json:"student_id" db:"student_id" validate:"required"`
	CourseID        int64      `json:"course_id" db:"course_id" validate:"required"`
	Student         *User      `json:"student,omitempty" db:"-"`
	Course          *Course    `json:"course,omitempty" db:"-"`
	EnrolledAt      time.Time  `json:"enrolled_at" db:"enrolled_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	ProgressPercent float64    `json:"progress_percent" db:"progress_percent"`
	LastAccessedAt  *time.Time `json:"last_accessed_at,omitempty" db:"last_accessed_at"`
}

// EnrollRequest represents the request to enroll in a course
type EnrollRequest struct {
	CourseID int64 `json:"course_id" validate:"required"`
}

// ListEnrollmentsRequest represents query parameters for listing enrollments
type ListEnrollmentsRequest struct {
	PaginationRequest
	SortRequest

	// Filters
	ProgressMin *int    `form:"progress_min" json:"progress_min"` // 0-100
	ProgressMax *int    `form:"progress_max" json:"progress_max"` // 0-100
	DateFrom    *string `form:"date_from" json:"date_from"`       // ISO date
	DateTo      *string `form:"date_to" json:"date_to"`           // ISO date
	Completed   *bool   `form:"completed" json:"completed"`
}

// Validate validates the list enrollments request
func (r *ListEnrollmentsRequest) Validate() error {
	// Validate pagination
	r.PaginationRequest.Validate()

	// Validate sort fields
	allowedSortFields := []string{"enrolled_at", "progress_percent", "last_accessed_at"}
	if !r.SortRequest.Validate(allowedSortFields) {
		return ErrInvalidSortField
	}

	// Validate progress range
	if r.ProgressMin != nil && (*r.ProgressMin < 0 || *r.ProgressMin > 100) {
		return ErrInvalidFilter
	}
	if r.ProgressMax != nil && (*r.ProgressMax < 0 || *r.ProgressMax > 100) {
		return ErrInvalidFilter
	}
	if r.ProgressMin != nil && r.ProgressMax != nil && *r.ProgressMin > *r.ProgressMax {
		return ErrInvalidFilter
	}

	return nil
}

// GetSortColumn returns the database column name for sorting
func (r *ListEnrollmentsRequest) GetSortColumn() string {
	if r.SortBy == "" {
		return "enrolled_at"
	}
	return r.SortBy
}

// GetSortDirection returns the sort direction
func (r *ListEnrollmentsRequest) GetSortDirection() string {
	if r.SortOrder == "" {
		return "DESC"
	}
	if r.SortOrder == "asc" {
		return "ASC"
	}
	return "DESC"
}
