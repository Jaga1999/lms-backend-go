package repository

import (
	"context"

	"github.com/Jaga1999/lms-backend/internal/domain"
)

// CourseRepository defines the interface for course data access
type CourseRepository interface {
	Create(ctx context.Context, course *domain.Course) error
	GetByID(ctx context.Context, id int64) (*domain.Course, error)
	Update(ctx context.Context, course *domain.Course) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*domain.Course, error)
	ListByInstructor(ctx context.Context, instructorID int64, limit, offset int) ([]*domain.Course, error)
	ListPublished(ctx context.Context, limit, offset int) ([]*domain.Course, error)
	ListWithFilters(ctx context.Context, req *domain.ListCoursesRequest) ([]*domain.Course, error)
	Count(ctx context.Context) (int64, error)
	CountWithFilters(ctx context.Context, req *domain.ListCoursesRequest) (int64, error)
}
