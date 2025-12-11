package repository

import (
	"context"

	"github.com/Jaga1999/lms-backend/internal/domain"
)

// LessonRepository defines the interface for lesson data access
type LessonRepository interface {
	Create(ctx context.Context, lesson *domain.Lesson) error
	GetByID(ctx context.Context, id int64) (*domain.Lesson, error)
	Update(ctx context.Context, lesson *domain.Lesson) error
	Delete(ctx context.Context, id int64) error
	ListByCourse(ctx context.Context, courseID int64) ([]*domain.Lesson, error)
	Count(ctx context.Context) (int64, error)
}
