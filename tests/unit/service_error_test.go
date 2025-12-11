package unit

import (
	"context"
	"errors"
	"testing"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/tests/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCourseRepo for error testing
type MockCourseRepo struct {
	mock.Mock
}

func (m *MockCourseRepo) Create(ctx context.Context, course *domain.Course) error {
	args := m.Called(ctx, course)
	return args.Error(0)
}
func (m *MockCourseRepo) GetByID(ctx context.Context, id int64) (*domain.Course, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Course), args.Error(1)
}
func (m *MockCourseRepo) Update(ctx context.Context, course *domain.Course) error {
	args := m.Called(ctx, course)
	return args.Error(0)
}
func (m *MockCourseRepo) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockCourseRepo) List(ctx context.Context, limit, offset int) ([]*domain.Course, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*domain.Course), args.Error(1)
}
func (m *MockCourseRepo) ListWithFilters(ctx context.Context, req *domain.ListCoursesRequest) ([]*domain.Course, error) {
	args := m.Called(ctx, req)
	return args.Get(0).([]*domain.Course), args.Error(1)
}
func (m *MockCourseRepo) ListPublished(ctx context.Context, limit, offset int) ([]*domain.Course, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*domain.Course), args.Error(1)
}
func (m *MockCourseRepo) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockCourseRepo) CountWithFilters(ctx context.Context, req *domain.ListCoursesRequest) (int64, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockCourseRepo) ListByInstructor(ctx context.Context, instructorID int64, limit, offset int) ([]*domain.Course, error) {
	args := m.Called(ctx, instructorID, limit, offset)
	return args.Get(0).([]*domain.Course), args.Error(1)
}

func TestCourseService_Errors(t *testing.T) {
	mockRepo := new(MockCourseRepo)
	mockUserRepo := testutil.NewMockUserRepository()

	// Create service
	svc := service.NewCourseService(mockRepo, mockUserRepo, nil)

	t.Run("Create Course - Repository Error", func(t *testing.T) {
		// Mock user exists as instructor
		instructor := &domain.User{ID: 1, Role: domain.RoleInstructor}
		mockUserRepo.Users[1] = instructor

		// Mock repository create error
		mockRepo.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error")).Once()

		req := &domain.CreateCourseRequest{
			Title:       "Error Course",
			Description: "Description longer than 10 chars",
			Category:    "Test",
			Level:       "beginner",
			Duration:    60,
		}

		_, err := svc.CreateCourse(context.Background(), req, 1)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "db error")
		mockRepo.AssertExpectations(t)
	})

	t.Run("Get Course - Not Found", func(t *testing.T) {
		// Mock GetByID returning nil, err
		mockRepo.On("GetByID", mock.Anything, int64(999)).Return(nil, errors.New("not found")).Once()

		_, err := svc.GetCourse(context.Background(), 999)
		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}
