package repository

import (
	"context"

	"github.com/Jaga1999/lms-backend/internal/domain"
)

// ProgressRepository defines the interface for progress data access
type ProgressRepository interface {
	Create(ctx context.Context, progress *domain.Progress) error
	GetByID(ctx context.Context, id int64) (*domain.Progress, error)
	GetByStudentAndLesson(ctx context.Context, studentID, lessonID int64) (*domain.Progress, error)
	Update(ctx context.Context, progress *domain.Progress) error
	Delete(ctx context.Context, id int64) error
	ListByEnrollment(ctx context.Context, enrollmentID int64) ([]*domain.Progress, error)
	Count(ctx context.Context) (int64, error)
}
