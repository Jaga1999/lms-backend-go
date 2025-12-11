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

func TestCourseService_CreateCourse(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Instructor Creates Course", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		// Create instructor
		instructor := &domain.User{
			ID:    1,
			Name:  "Test Instructor",
			Email: "instructor@example.com",
			Role:  domain.RoleInstructor,
		}
		err := userRepo.Create(ctx, instructor)
		require.NoError(t, err)

		req := &domain.CreateCourseRequest{
			Title:       "Introduction to Go",
			Description: "Learn Go programming",
			Duration:    600,
			Level:       "Beginner",
			Category:    "Programming",
		}

		course, err := courseService.CreateCourse(ctx, req, instructor.ID)

		require.NoError(t, err)
		assert.NotNil(t, course)
		assert.Equal(t, req.Title, course.Title)
		assert.Equal(t, req.Description, course.Description)
		assert.Equal(t, instructor.ID, course.InstructorID)
		assert.False(t, course.IsPublished) // Should be unpublished by default
	})

	t.Run("Success - Admin Creates Course", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		// Create admin
		admin := &domain.User{
			ID:    1,
			Name:  "Test Admin",
			Email: "admin@example.com",
			Role:  domain.RoleAdmin,
		}
		err := userRepo.Create(ctx, admin)
		require.NoError(t, err)

		req := &domain.CreateCourseRequest{
			Title:       "Advanced Topics",
			Description: "Advanced course",
			Duration:    1200,
			Level:       "Advanced",
			Category:    "Programming",
		}

		course, err := courseService.CreateCourse(ctx, req, admin.ID)

		require.NoError(t, err)
		assert.NotNil(t, course)
	})

	t.Run("Error - Student Cannot Create Course", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		// Create student
		student := &domain.User{
			ID:    1,
			Name:  "Test Student",
			Email: "student@example.com",
			Role:  domain.RoleStudent,
		}
		err := userRepo.Create(ctx, student)
		require.NoError(t, err)

		req := &domain.CreateCourseRequest{
			Title:       "Unauthorized Course",
			Description: "Should fail",
		}

		course, err := courseService.CreateCourse(ctx, req, student.ID)

		assert.Error(t, err)
		assert.Nil(t, course)
		assert.Contains(t, err.Error(), "only instructors and admins")
	})

	t.Run("Error - Instructor Not Found", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		req := &domain.CreateCourseRequest{
			Title:       "Test Course",
			Description: "Test",
		}

		course, err := courseService.CreateCourse(ctx, req, 999)

		assert.Error(t, err)
		assert.Nil(t, course)
		assert.Contains(t, err.Error(), "instructor not found")
	})
}

func TestCourseService_UpdateCourse(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Instructor Updates Own Course", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		// Create instructor and course
		instructor := &domain.User{ID: 1, Role: domain.RoleInstructor}
		userRepo.Create(ctx, instructor)

		course := &domain.Course{
			ID:           1,
			Title:        "Original Title",
			InstructorID: instructor.ID,
		}
		courseRepo.Create(ctx, course)

		newTitle := "Updated Title"
		published := true
		req := &domain.UpdateCourseRequest{
			Title:       &newTitle,
			IsPublished: &published,
		}

		updated, err := courseService.UpdateCourse(ctx, course.ID, req, instructor.ID, instructor.Role)

		require.NoError(t, err)
		assert.Equal(t, newTitle, updated.Title)
		assert.True(t, updated.IsPublished)
	})

	t.Run("Success - Admin Updates Any Course", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		// Create instructor and admin
		instructor := &domain.User{ID: 1, Role: domain.RoleInstructor}
		admin := &domain.User{ID: 2, Role: domain.RoleAdmin}
		userRepo.Create(ctx, instructor)
		userRepo.Create(ctx, admin)

		course := &domain.Course{
			ID:           1,
			Title:        "Original",
			InstructorID: instructor.ID,
		}
		courseRepo.Create(ctx, course)

		newTitle := "Admin Updated"
		req := &domain.UpdateCourseRequest{
			Title: &newTitle,
		}

		updated, err := courseService.UpdateCourse(ctx, course.ID, req, admin.ID, admin.Role)

		require.NoError(t, err)
		assert.Equal(t, newTitle, updated.Title)
	})

	t.Run("Error - Unauthorized Update", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		instructor1 := &domain.User{ID: 1, Role: domain.RoleInstructor}
		instructor2 := &domain.User{ID: 2, Role: domain.RoleInstructor}
		userRepo.Create(ctx, instructor1)
		userRepo.Create(ctx, instructor2)

		course := &domain.Course{
			ID:           1,
			Title:        "Original",
			InstructorID: instructor1.ID,
		}
		courseRepo.Create(ctx, course)

		newTitle := "Unauthorized"
		req := &domain.UpdateCourseRequest{
			Title: &newTitle,
		}

		updated, err := courseService.UpdateCourse(ctx, course.ID, req, instructor2.ID, instructor2.Role)

		assert.Error(t, err)
		assert.Nil(t, updated)
		assert.Contains(t, err.Error(), "unauthorized")
	})
}

func TestCourseService_DeleteCourse(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - Instructor Deletes Own Course", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		instructor := &domain.User{ID: 1, Role: domain.RoleInstructor}
		userRepo.Create(ctx, instructor)

		course := &domain.Course{
			ID:           1,
			Title:        "To Delete",
			InstructorID: instructor.ID,
		}
		courseRepo.Create(ctx, course)

		err := courseService.DeleteCourse(ctx, course.ID, instructor.ID, instructor.Role)

		assert.NoError(t, err)
	})

	t.Run("Error - Unauthorized Delete", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		instructor1 := &domain.User{ID: 1, Role: domain.RoleInstructor}
		instructor2 := &domain.User{ID: 2, Role: domain.RoleInstructor}
		userRepo.Create(ctx, instructor1)
		userRepo.Create(ctx, instructor2)

		course := &domain.Course{
			ID:           1,
			InstructorID: instructor1.ID,
		}
		courseRepo.Create(ctx, course)

		err := courseService.DeleteCourse(ctx, course.ID, instructor2.ID, instructor2.Role)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unauthorized")
	})
}

func TestCourseService_ListCourses(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - List Published Courses Only", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		// Create published and unpublished courses
		published := &domain.Course{ID: 1, Title: "Published", IsPublished: true}
		unpublished := &domain.Course{ID: 2, Title: "Unpublished", IsPublished: false}
		courseRepo.Create(ctx, published)
		courseRepo.Create(ctx, unpublished)

		courses, err := courseService.ListCourses(ctx, 10, 0)

		require.NoError(t, err)
		assert.Len(t, courses, 1)
		assert.Equal(t, "Published", courses[0].Title)
	})
}

func TestCourseService_ListInstructorCourses(t *testing.T) {
	ctx := context.Background()

	t.Run("Success - List Instructor's Courses", func(t *testing.T) {
		userRepo := testutil.NewMockUserRepository()
		courseRepo := testutil.NewMockCourseRepository()
		courseService := service.NewCourseService(courseRepo, userRepo, nil)

		instructor1 := &domain.User{ID: 1, Role: domain.RoleInstructor}
		instructor2 := &domain.User{ID: 2, Role: domain.RoleInstructor}
		userRepo.Create(ctx, instructor1)
		userRepo.Create(ctx, instructor2)

		course1 := &domain.Course{ID: 1, Title: "Course 1", InstructorID: instructor1.ID}
		course2 := &domain.Course{ID: 2, Title: "Course 2", InstructorID: instructor1.ID}
		course3 := &domain.Course{ID: 3, Title: "Course 3", InstructorID: instructor2.ID}
		courseRepo.Create(ctx, course1)
		courseRepo.Create(ctx, course2)
		courseRepo.Create(ctx, course3)

		courses, err := courseService.ListInstructorCourses(ctx, instructor1.ID, 10, 0)

		require.NoError(t, err)
		assert.Len(t, courses, 2)
	})
}
