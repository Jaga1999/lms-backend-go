package unit

import (
	"context"
	"testing"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/tests/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnrollmentService_EnrollStudent(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Enroll in Published Course", func(t *testing.T) {
		enrollmentRepo := testutil.NewMockEnrollmentRepository()
		courseRepo := testutil.NewMockCourseRepository()
		userRepo := testutil.NewMockUserRepository()
		enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

		// Create a published course
		course := &domain.Course{
			ID:          1,
			Title:       "Test Course",
			IsPublished: true,
		}
		courseRepo.Create(ctx, course)

		studentID := int64(1)
		enrollment, err := enrollmentService.EnrollStudent(ctx, studentID, course.ID)

		require.NoError(t, err)
		require.NotNil(t, enrollment)
		assert.Equal(t, studentID, enrollment.StudentID)
		assert.Equal(t, course.ID, enrollment.CourseID)
		assert.Equal(t, float64(0), enrollment.ProgressPercent)
	})

	t.Run("Error - Course Not Found", func(t *testing.T) {
		enrollmentRepo := testutil.NewMockEnrollmentRepository()
		courseRepo := testutil.NewMockCourseRepository()
		userRepo := testutil.NewMockUserRepository()
		enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

		studentID := int64(1)
		courseID := int64(999)

		enrollment, err := enrollmentService.EnrollStudent(ctx, studentID, courseID)

		assert.Error(t, err)
		assert.Nil(t, enrollment)
		assert.Contains(t, err.Error(), "course not found")
	})

	t.Run("Error - Course Not Published", func(t *testing.T) {
		enrollmentRepo := testutil.NewMockEnrollmentRepository()
		courseRepo := testutil.NewMockCourseRepository()
		userRepo := testutil.NewMockUserRepository()
		enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

		// Create an unpublished course
		course := &domain.Course{
			ID:          1,
			Title:       "Unpublished Course",
			IsPublished: false,
		}
		courseRepo.Create(ctx, course)

		studentID := int64(1)
		enrollment, err := enrollmentService.EnrollStudent(ctx, studentID, course.ID)

		assert.Error(t, err)
		assert.Nil(t, enrollment)
		assert.Contains(t, err.Error(), "not published")
	})

	t.Run("Error - Already Enrolled", func(t *testing.T) {
		enrollmentRepo := testutil.NewMockEnrollmentRepository()
		courseRepo := testutil.NewMockCourseRepository()
		userRepo := testutil.NewMockUserRepository()
		enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

		// Create a published course
		course := &domain.Course{
			ID:          1,
			Title:       "Test Course",
			IsPublished: true,
		}
		courseRepo.Create(ctx, course)

		studentID := int64(1)

		// Enroll first time
		_, err := enrollmentService.EnrollStudent(ctx, studentID, course.ID)
		require.NoError(t, err)

		// Try to enroll again
		enrollment, err := enrollmentService.EnrollStudent(ctx, studentID, course.ID)

		assert.Error(t, err)
		assert.Nil(t, enrollment)
		assert.Contains(t, err.Error(), "already enrolled")
	})
}

func TestEnrollmentService_GetStudentEnrollments(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Get Student Enrollments", func(t *testing.T) {
		enrollmentRepo := testutil.NewMockEnrollmentRepository()
		courseRepo := testutil.NewMockCourseRepository()
		userRepo := testutil.NewMockUserRepository()
		enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

		// Create courses
		course1 := &domain.Course{ID: 1, Title: "Course 1", IsPublished: true}
		course2 := &domain.Course{ID: 2, Title: "Course 2", IsPublished: true}
		courseRepo.Create(ctx, course1)
		courseRepo.Create(ctx, course2)

		studentID := int64(1)

		// Enroll in both courses
		enrollmentService.EnrollStudent(ctx, studentID, course1.ID)
		enrollmentService.EnrollStudent(ctx, studentID, course2.ID)

		enrollments, err := enrollmentService.GetStudentEnrollments(ctx, studentID, 10, 0)

		require.NoError(t, err)
		assert.Len(t, enrollments, 2)
	})

	t.Run("Success - Empty Enrollments", func(t *testing.T) {
		enrollmentRepo := testutil.NewMockEnrollmentRepository()
		courseRepo := testutil.NewMockCourseRepository()
		userRepo := testutil.NewMockUserRepository()
		enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

		studentID := int64(999)

		enrollments, err := enrollmentService.GetStudentEnrollments(ctx, studentID, 10, 0)

		require.NoError(t, err)
		assert.Empty(t, enrollments)
	})
}

func TestEnrollmentService_GetCourseEnrollments(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Get Course Enrollments", func(t *testing.T) {
		enrollmentRepo := testutil.NewMockEnrollmentRepository()
		courseRepo := testutil.NewMockCourseRepository()
		userRepo := testutil.NewMockUserRepository()
		enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

		// Create course
		course := &domain.Course{ID: 1, Title: "Popular Course", IsPublished: true}
		courseRepo.Create(ctx, course)

		// Enroll multiple students
		enrollmentService.EnrollStudent(ctx, 1, course.ID)
		enrollmentService.EnrollStudent(ctx, 2, course.ID)
		enrollmentService.EnrollStudent(ctx, 3, course.ID)

		enrollments, err := enrollmentService.GetCourseEnrollments(ctx, course.ID, 10, 0)

		require.NoError(t, err)
		assert.Len(t, enrollments, 3)
	})

	t.Run("Success - No Enrollments", func(t *testing.T) {
		enrollmentRepo := testutil.NewMockEnrollmentRepository()
		courseRepo := testutil.NewMockCourseRepository()
		userRepo := testutil.NewMockUserRepository()
		enrollmentService := service.NewEnrollmentService(enrollmentRepo, courseRepo, userRepo)

		courseID := int64(999)

		enrollments, err := enrollmentService.GetCourseEnrollments(ctx, courseID, 10, 0)

		require.NoError(t, err)
		assert.Empty(t, enrollments)
	})
}
