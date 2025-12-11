package repository

import (
	"context"

	"github.com/Jaga1999/lms-backend/internal/domain"
)

// EnrollmentRepository defines the interface for enrollment data access
type EnrollmentRepository interface {
	Create(ctx context.Context, enrollment *domain.Enrollment) error
	GetByID(ctx context.Context, id int64) (*domain.Enrollment, error)
	GetByStudentAndCourse(ctx context.Context, studentID, courseID int64) (*domain.Enrollment, error)
	Update(ctx context.Context, enrollment *domain.Enrollment) error
	Delete(ctx context.Context, id int64) error
	ListByStudent(ctx context.Context, studentID int64, limit, offset int) ([]*domain.Enrollment, error)
	ListByCourse(ctx context.Context, courseID int64, limit, offset int) ([]*domain.Enrollment, error)
	ListByStudentWithFilters(ctx context.Context, studentID int64, req *domain.ListEnrollmentsRequest) ([]*domain.Enrollment, error)
	ListByCourseWithFilters(ctx context.Context, courseID int64, req *domain.ListEnrollmentsRequest) ([]*domain.Enrollment, error)
	CountByStudent(ctx context.Context, studentID int64, req *domain.ListEnrollmentsRequest) (int64, error)
	CountByCourse(ctx context.Context, courseID int64, req *domain.ListEnrollmentsRequest) (int64, error)
	Count(ctx context.Context) (int64, error)
}
