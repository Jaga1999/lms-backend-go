package service

import (
	"context"
	"errors"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/repository"
	"github.com/Jaga1999/lms-backend/pkg/logger"
	"go.uber.org/zap"
)

type EnrollmentService struct {
	enrollmentRepo repository.EnrollmentRepository
	courseRepo     repository.CourseRepository
	userRepo       repository.UserRepository
}

func NewEnrollmentService(enrollmentRepo repository.EnrollmentRepository, courseRepo repository.CourseRepository, userRepo repository.UserRepository) *EnrollmentService {
	return &EnrollmentService{
		enrollmentRepo: enrollmentRepo,
		courseRepo:     courseRepo,
		userRepo:       userRepo,
	}
}

func (s *EnrollmentService) EnrollStudent(ctx context.Context, studentID, courseID int64) (*domain.Enrollment, error) {
	// Verify course exists and is published
	course, err := s.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return nil, errors.New("course not found")
	}

	if !course.IsPublished {
		return nil, errors.New("course is not published")
	}

	// Check if already enrolled
	existing, _ := s.enrollmentRepo.GetByStudentAndCourse(ctx, studentID, courseID)
	if existing != nil {
		return nil, errors.New("already enrolled in this course")
	}

	enrollment := &domain.Enrollment{
		StudentID:       studentID,
		CourseID:        courseID,
		ProgressPercent: 0,
	}

	err = s.enrollmentRepo.Create(ctx, enrollment)
	if err != nil {
		return nil, err
	}

	// Send enrollment notification asynchronously using goroutine
	go s.sendEnrollmentNotification(studentID, courseID)

	return enrollment, nil
}

func (s *EnrollmentService) sendEnrollmentNotification(studentID, courseID int64) {
	// This is a placeholder for async notification logic
	// In production, this would send emails, push notifications, etc.
	logger.Info("Enrollment notification",
		zap.Int64("student_id", studentID),
		zap.Int64("course_id", courseID),
	)
}

func (s *EnrollmentService) GetStudentEnrollments(ctx context.Context, studentID int64, limit, offset int) ([]*domain.Enrollment, error) {
	return s.enrollmentRepo.ListByStudent(ctx, studentID, limit, offset)
}

func (s *EnrollmentService) GetCourseEnrollments(ctx context.Context, courseID int64, limit, offset int) ([]*domain.Enrollment, error) {
	return s.enrollmentRepo.ListByCourse(ctx, courseID, limit, offset)
}

// GetStudentEnrollmentsWithFilters gets student enrollments with filters and pagination
func (s *EnrollmentService) GetStudentEnrollmentsWithFilters(ctx context.Context, studentID int64, req *domain.ListEnrollmentsRequest) (*domain.PaginatedResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Get enrollments with filters
	enrollments, err := s.enrollmentRepo.ListByStudentWithFilters(ctx, studentID, req)
	if err != nil {
		return nil, err
	}

	// Get total count
	total, err := s.enrollmentRepo.CountByStudent(ctx, studentID, req)
	if err != nil {
		return nil, err
	}

	// Build pagination metadata
	pagination := domain.NewPaginationMetadata(total, req.Page, req.Limit)

	return &domain.PaginatedResponse{
		Success:    true,
		Data:       enrollments,
		Pagination: pagination,
	}, nil
}

// GetCourseEnrollmentsWithFilters gets course enrollments with filters and pagination
func (s *EnrollmentService) GetCourseEnrollmentsWithFilters(ctx context.Context, courseID int64, req *domain.ListEnrollmentsRequest) (*domain.PaginatedResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Get enrollments with filters
	enrollments, err := s.enrollmentRepo.ListByCourseWithFilters(ctx, courseID, req)
	if err != nil {
		return nil, err
	}

	// Get total count
	total, err := s.enrollmentRepo.CountByCourse(ctx, courseID, req)
	if err != nil {
		return nil, err
	}

	// Build pagination metadata
	pagination := domain.NewPaginationMetadata(total, req.Page, req.Limit)

	return &domain.PaginatedResponse{
		Success:    true,
		Data:       enrollments,
		Pagination: pagination,
	}, nil
}
