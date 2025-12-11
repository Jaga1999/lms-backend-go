package testutil

import (
	"context"
	"errors"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
)

// Common errors for mocks
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrCourseNotFound     = errors.New("course not found")
	ErrEnrollmentNotFound = errors.New("enrollment not found")
	ErrAlreadyEnrolled    = errors.New("already enrolled")
)

// MockUserRepository is a mock implementation of UserRepository for testing
type MockUserRepository struct {
	Users           map[int64]*domain.User
	EmailToUser     map[string]*domain.User
	NextID          int64
	CreateError     error
	GetByIDError    error
	GetByEmailError error
	UpdateError     error
	DeleteError     error
}

// NewMockUserRepository creates a new mock user repository
func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		Users:       make(map[int64]*domain.User),
		EmailToUser: make(map[string]*domain.User),
		NextID:      1,
	}
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	if m.CreateError != nil {
		return m.CreateError
	}
	if _, exists := m.EmailToUser[user.Email]; exists {
		return ErrEmailAlreadyExists
	}
	user.ID = m.NextID
	m.NextID++
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	m.Users[user.ID] = user
	m.EmailToUser[user.Email] = user
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	if m.GetByIDError != nil {
		return nil, m.GetByIDError
	}
	user, exists := m.Users[id]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if m.GetByEmailError != nil {
		return nil, m.GetByEmailError
	}
	user, exists := m.EmailToUser[email]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (m *MockUserRepository) Update(ctx context.Context, user *domain.User) error {
	if m.UpdateError != nil {
		return m.UpdateError
	}
	if _, exists := m.Users[user.ID]; !exists {
		return ErrUserNotFound
	}
	user.UpdatedAt = time.Now()
	m.Users[user.ID] = user
	m.EmailToUser[user.Email] = user
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id int64) error {
	if m.DeleteError != nil {
		return m.DeleteError
	}
	user, exists := m.Users[id]
	if !exists {
		return ErrUserNotFound
	}
	delete(m.EmailToUser, user.Email)
	delete(m.Users, id)
	return nil
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	users := make([]*domain.User, 0)
	for _, user := range m.Users {
		users = append(users, user)
	}
	return users, nil
}

func (m *MockUserRepository) Count(ctx context.Context) (int64, error) {
	return int64(len(m.Users)), nil
}

// MockCourseRepository is a mock implementation of CourseRepository for testing
type MockCourseRepository struct {
	Courses               map[int64]*domain.Course
	NextID                int64
	CreateError           error
	GetByIDError          error
	UpdateError           error
	DeleteError           error
	ListError             error
	ListByInstructorError error
}

// NewMockCourseRepository creates a new mock course repository
func NewMockCourseRepository() *MockCourseRepository {
	return &MockCourseRepository{
		Courses: make(map[int64]*domain.Course),
		NextID:  1,
	}
}

func (m *MockCourseRepository) Create(ctx context.Context, course *domain.Course) error {
	if m.CreateError != nil {
		return m.CreateError
	}
	course.ID = m.NextID
	m.NextID++
	course.CreatedAt = time.Now()
	course.UpdatedAt = time.Now()
	m.Courses[course.ID] = course
	return nil
}

func (m *MockCourseRepository) GetByID(ctx context.Context, id int64) (*domain.Course, error) {
	if m.GetByIDError != nil {
		return nil, m.GetByIDError
	}
	course, exists := m.Courses[id]
	if !exists {
		return nil, ErrCourseNotFound
	}
	return course, nil
}

func (m *MockCourseRepository) Update(ctx context.Context, course *domain.Course) error {
	if m.UpdateError != nil {
		return m.UpdateError
	}
	if _, exists := m.Courses[course.ID]; !exists {
		return ErrCourseNotFound
	}
	course.UpdatedAt = time.Now()
	m.Courses[course.ID] = course
	return nil
}

func (m *MockCourseRepository) Delete(ctx context.Context, id int64) error {
	if m.DeleteError != nil {
		return m.DeleteError
	}
	if _, exists := m.Courses[id]; !exists {
		return ErrCourseNotFound
	}
	delete(m.Courses, id)
	return nil
}

func (m *MockCourseRepository) List(ctx context.Context, limit, offset int) ([]*domain.Course, error) {
	if m.ListError != nil {
		return nil, m.ListError
	}
	courses := make([]*domain.Course, 0)
	for _, course := range m.Courses {
		courses = append(courses, course)
	}
	return courses, nil
}

func (m *MockCourseRepository) ListByInstructor(ctx context.Context, instructorID int64, limit, offset int) ([]*domain.Course, error) {
	if m.ListByInstructorError != nil {
		return nil, m.ListByInstructorError
	}
	courses := make([]*domain.Course, 0)
	for _, course := range m.Courses {
		if course.InstructorID == instructorID {
			courses = append(courses, course)
		}
	}
	return courses, nil
}

func (m *MockCourseRepository) ListPublished(ctx context.Context, limit, offset int) ([]*domain.Course, error) {
	if m.ListError != nil {
		return nil, m.ListError
	}
	courses := make([]*domain.Course, 0)
	for _, course := range m.Courses {
		if course.IsPublished {
			courses = append(courses, course)
		}
	}
	return courses, nil
}

func (m *MockCourseRepository) Count(ctx context.Context) (int64, error) {
	return int64(len(m.Courses)), nil
}

func (m *MockCourseRepository) ListWithFilters(ctx context.Context, req *domain.ListCoursesRequest) ([]*domain.Course, error) {
	if m.ListError != nil {
		return nil, m.ListError
	}
	// Simple implementation for testing - just return all courses
	courses := make([]*domain.Course, 0)
	for _, course := range m.Courses {
		courses = append(courses, course)
	}
	return courses, nil
}

func (m *MockCourseRepository) CountWithFilters(ctx context.Context, req *domain.ListCoursesRequest) (int64, error) {
	return int64(len(m.Courses)), nil
}

// MockEnrollmentRepository is a mock implementation of EnrollmentRepository for testing
type MockEnrollmentRepository struct {
	Enrollments                map[int64]*domain.Enrollment
	NextID                     int64
	CreateError                error
	GetByIDError               error
	GetByStudentAndCourseError error
	UpdateError                error
	DeleteError                error
	ListByStudentError         error
	ListByCourseError          error
}

// NewMockEnrollmentRepository creates a new mock enrollment repository
func NewMockEnrollmentRepository() *MockEnrollmentRepository {
	return &MockEnrollmentRepository{
		Enrollments: make(map[int64]*domain.Enrollment),
		NextID:      1,
	}
}

func (m *MockEnrollmentRepository) Create(ctx context.Context, enrollment *domain.Enrollment) error {
	if m.CreateError != nil {
		return m.CreateError
	}
	// Check if already enrolled
	for _, e := range m.Enrollments {
		if e.StudentID == enrollment.StudentID && e.CourseID == enrollment.CourseID {
			return ErrAlreadyEnrolled
		}
	}
	enrollment.ID = m.NextID
	m.NextID++
	enrollment.EnrolledAt = time.Now()
	m.Enrollments[enrollment.ID] = enrollment
	return nil
}

func (m *MockEnrollmentRepository) GetByID(ctx context.Context, id int64) (*domain.Enrollment, error) {
	if m.GetByIDError != nil {
		return nil, m.GetByIDError
	}
	enrollment, exists := m.Enrollments[id]
	if !exists {
		return nil, ErrEnrollmentNotFound
	}
	return enrollment, nil
}

func (m *MockEnrollmentRepository) GetByStudentAndCourse(ctx context.Context, studentID, courseID int64) (*domain.Enrollment, error) {
	if m.GetByStudentAndCourseError != nil {
		return nil, m.GetByStudentAndCourseError
	}
	for _, enrollment := range m.Enrollments {
		if enrollment.StudentID == studentID && enrollment.CourseID == courseID {
			return enrollment, nil
		}
	}
	return nil, ErrEnrollmentNotFound
}

func (m *MockEnrollmentRepository) Update(ctx context.Context, enrollment *domain.Enrollment) error {
	if m.UpdateError != nil {
		return m.UpdateError
	}
	if _, exists := m.Enrollments[enrollment.ID]; !exists {
		return ErrEnrollmentNotFound
	}
	m.Enrollments[enrollment.ID] = enrollment
	return nil
}

func (m *MockEnrollmentRepository) Delete(ctx context.Context, id int64) error {
	if m.DeleteError != nil {
		return m.DeleteError
	}
	if _, exists := m.Enrollments[id]; !exists {
		return ErrEnrollmentNotFound
	}
	delete(m.Enrollments, id)
	return nil
}

func (m *MockEnrollmentRepository) ListByStudent(ctx context.Context, studentID int64, limit, offset int) ([]*domain.Enrollment, error) {
	if m.ListByStudentError != nil {
		return nil, m.ListByStudentError
	}
	enrollments := make([]*domain.Enrollment, 0)
	for _, enrollment := range m.Enrollments {
		if enrollment.StudentID == studentID {
			enrollments = append(enrollments, enrollment)
		}
	}
	return enrollments, nil
}

func (m *MockEnrollmentRepository) ListByCourse(ctx context.Context, courseID int64, limit, offset int) ([]*domain.Enrollment, error) {
	if m.ListByCourseError != nil {
		return nil, m.ListByCourseError
	}
	enrollments := make([]*domain.Enrollment, 0)
	for _, enrollment := range m.Enrollments {
		if enrollment.CourseID == courseID {
			enrollments = append(enrollments, enrollment)
		}
	}
	return enrollments, nil
}

func (m *MockEnrollmentRepository) Count(ctx context.Context) (int64, error) {
	return int64(len(m.Enrollments)), nil
}

func (m *MockEnrollmentRepository) ListByStudentWithFilters(ctx context.Context, studentID int64, req *domain.ListEnrollmentsRequest) ([]*domain.Enrollment, error) {
	if m.ListByStudentError != nil {
		return nil, m.ListByStudentError
	}
	enrollments := make([]*domain.Enrollment, 0)
	for _, enrollment := range m.Enrollments {
		if enrollment.StudentID == studentID {
			enrollments = append(enrollments, enrollment)
		}
	}
	return enrollments, nil
}

func (m *MockEnrollmentRepository) ListByCourseWithFilters(ctx context.Context, courseID int64, req *domain.ListEnrollmentsRequest) ([]*domain.Enrollment, error) {
	if m.ListByCourseError != nil {
		return nil, m.ListByCourseError
	}
	enrollments := make([]*domain.Enrollment, 0)
	for _, enrollment := range m.Enrollments {
		if enrollment.CourseID == courseID {
			enrollments = append(enrollments, enrollment)
		}
	}
	return enrollments, nil
}

func (m *MockEnrollmentRepository) CountByStudent(ctx context.Context, studentID int64, req *domain.ListEnrollmentsRequest) (int64, error) {
	count := int64(0)
	for _, enrollment := range m.Enrollments {
		if enrollment.StudentID == studentID {
			count++
		}
	}
	return count, nil
}

func (m *MockEnrollmentRepository) CountByCourse(ctx context.Context, courseID int64, req *domain.ListEnrollmentsRequest) (int64, error) {
	count := int64(0)
	for _, enrollment := range m.Enrollments {
		if enrollment.CourseID == courseID {
			count++
		}
	}
	return count, nil
}
