package service

import (
	"context"
	"errors"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/repository"
)

type CourseService struct {
	courseRepo   repository.CourseRepository
	userRepo     repository.UserRepository
	cacheService *CacheService
}

func NewCourseService(courseRepo repository.CourseRepository, userRepo repository.UserRepository, cacheService *CacheService) *CourseService {
	return &CourseService{
		courseRepo:   courseRepo,
		userRepo:     userRepo,
		cacheService: cacheService,
	}
}

func (s *CourseService) CreateCourse(ctx context.Context, req *domain.CreateCourseRequest, instructorID int64) (*domain.Course, error) {
	// Verify instructor exists
	instructor, err := s.userRepo.GetByID(ctx, instructorID)
	if err != nil {
		return nil, errors.New("instructor not found")
	}

	if instructor.Role != domain.RoleInstructor && instructor.Role != domain.RoleAdmin {
		return nil, errors.New("only instructors and admins can create courses")
	}

	course := &domain.Course{
		Title:        req.Title,
		Description:  req.Description,
		InstructorID: instructorID,
		Duration:     req.Duration,
		Level:        req.Level,
		Category:     req.Category,
		ThumbnailURL: req.ThumbnailURL,
		IsPublished:  false,
	}

	err = s.courseRepo.Create(ctx, course)
	if err != nil {
		return nil, err
	}

	// Invalidate course list caches (if cache is available)
	if s.cacheService != nil {
		_ = s.cacheService.InvalidateAllCourseLists(ctx) // Ignore cache errors
	}

	return course, nil
}

func (s *CourseService) GetCourse(ctx context.Context, id int64) (*domain.Course, error) {
	// Try cache first (if available)
	if s.cacheService != nil {
		cachedCourse, err := s.cacheService.GetCourse(ctx, id)
		if err == nil && cachedCourse != nil {
			return cachedCourse, nil
		}
		// Cache miss or error - continue to database
	}

	// Fetch from database
	course, err := s.courseRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Cache the result (if cache is available)
	if s.cacheService != nil {
		_ = s.cacheService.SetCourse(ctx, course) // Ignore cache errors
	}

	return course, nil
}

func (s *CourseService) UpdateCourse(ctx context.Context, id int64, req *domain.UpdateCourseRequest, userID int64, userRole domain.UserRole) (*domain.Course, error) {
	course, err := s.courseRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Check authorization
	if userRole != domain.RoleAdmin && course.InstructorID != userID {
		return nil, errors.New("unauthorized to update this course")
	}

	// Update fields
	if req.Title != nil {
		course.Title = *req.Title
	}
	if req.Description != nil {
		course.Description = *req.Description
	}
	if req.Duration != nil {
		course.Duration = *req.Duration
	}
	if req.Level != nil {
		course.Level = *req.Level
	}
	if req.Category != nil {
		course.Category = *req.Category
	}
	if req.ThumbnailURL != nil {
		course.ThumbnailURL = *req.ThumbnailURL
	}
	if req.IsPublished != nil {
		course.IsPublished = *req.IsPublished
	}

	err = s.courseRepo.Update(ctx, course)
	if err != nil {
		return nil, err
	}

	// Invalidate caches (if cache is available)
	if s.cacheService != nil {
		_ = s.cacheService.InvalidateCourse(ctx, id)     // Invalidate specific course
		_ = s.cacheService.InvalidateAllCourseLists(ctx) // Invalidate all lists
	}

	return course, nil
}

func (s *CourseService) DeleteCourse(ctx context.Context, id int64, userID int64, userRole domain.UserRole) error {
	course, err := s.courseRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Check authorization
	if userRole != domain.RoleAdmin && course.InstructorID != userID {
		return errors.New("unauthorized to delete this course")
	}

	err = s.courseRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	// Invalidate caches (if cache is available)
	if s.cacheService != nil {
		_ = s.cacheService.InvalidateCourse(ctx, id)     // Invalidate specific course
		_ = s.cacheService.InvalidateAllCourseLists(ctx) // Invalidate all lists
	}

	return nil
}

func (s *CourseService) ListCourses(ctx context.Context, limit, offset int) ([]*domain.Course, error) {
	return s.courseRepo.ListPublished(ctx, limit, offset)
}

func (s *CourseService) ListInstructorCourses(ctx context.Context, instructorID int64, limit, offset int) ([]*domain.Course, error) {
	return s.courseRepo.ListByInstructor(ctx, instructorID, limit, offset)
}

// ListCoursesWithFilters lists courses with filters and returns paginated response
func (s *CourseService) ListCoursesWithFilters(ctx context.Context, req *domain.ListCoursesRequest) (*domain.PaginatedResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Try cache first (if available and no filters applied)
	// Only cache simple paginated lists without filters for simplicity
	if s.cacheService != nil && req.Search == "" && req.Level == "" && req.Category == "" && req.InstructorID == nil {
		cachedCourses, err := s.cacheService.GetCourseList(ctx, req.Page, req.Limit)
		if err == nil && cachedCourses != nil {
			// Get total count for pagination
			total, err := s.courseRepo.CountWithFilters(ctx, req)
			if err == nil {
				pagination := domain.NewPaginationMetadata(total, req.Page, req.Limit)
				return &domain.PaginatedResponse{
					Success:    true,
					Data:       cachedCourses,
					Pagination: pagination,
				}, nil
			}
		}
		// Cache miss or error - continue to database
	}

	// Get courses with filters
	courses, err := s.courseRepo.ListWithFilters(ctx, req)
	if err != nil {
		return nil, err
	}

	// Get total count
	total, err := s.courseRepo.CountWithFilters(ctx, req)
	if err != nil {
		return nil, err
	}

	// Cache the result (if cache is available and no filters)
	if s.cacheService != nil && req.Search == "" && req.Level == "" && req.Category == "" && req.InstructorID == nil {
		_ = s.cacheService.SetCourseList(ctx, req.Page, req.Limit, courses) // Ignore cache errors
	}

	// Build pagination metadata
	pagination := domain.NewPaginationMetadata(total, req.Page, req.Limit)

	return &domain.PaginatedResponse{
		Success:    true,
		Data:       courses,
		Pagination: pagination,
	}, nil
}
