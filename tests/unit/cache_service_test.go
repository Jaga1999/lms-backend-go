package unit

import (
	"context"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/service"
	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCacheService_CourseOperations(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	cacheService := service.NewCacheService(redisClient)

	t.Run("Set and Get Course - Cache Hit", func(t *testing.T) {
		ctx := context.Background()
		course := &domain.Course{
			ID:          1,
			Title:       "Test Course",
			Description: "Test Description",
			IsPublished: true,
		}

		// Set course in cache
		err := cacheService.SetCourse(ctx, course)
		assert.NoError(t, err)

		// Get course from cache
		cachedCourse, err := cacheService.GetCourse(ctx, course.ID)
		assert.NoError(t, err)
		assert.NotNil(t, cachedCourse)
		assert.Equal(t, course.ID, cachedCourse.ID)
		assert.Equal(t, course.Title, cachedCourse.Title)
	})

	t.Run("Get Course - Cache Miss", func(t *testing.T) {
		ctx := context.Background()

		// Try to get non-existent course
		cachedCourse, err := cacheService.GetCourse(ctx, 999)
		assert.Error(t, err)
		assert.Nil(t, cachedCourse)
	})

	t.Run("Invalidate Course Cache", func(t *testing.T) {
		ctx := context.Background()
		course := &domain.Course{
			ID:    2,
			Title: "Course to Invalidate",
		}

		// Set course
		err := cacheService.SetCourse(ctx, course)
		require.NoError(t, err)

		// Verify it's cached
		_, err = cacheService.GetCourse(ctx, course.ID)
		assert.NoError(t, err)

		// Invalidate
		err = cacheService.InvalidateCourse(ctx, course.ID)
		assert.NoError(t, err)

		// Should be cache miss now
		_, err = cacheService.GetCourse(ctx, course.ID)
		assert.Error(t, err)
	})
}

func TestCacheService_UserOperations(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	cacheService := service.NewCacheService(redisClient)

	t.Run("Set and Get User - Cache Hit", func(t *testing.T) {
		ctx := context.Background()
		user := &domain.User{
			ID:    1,
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RoleStudent,
		}

		// Set user in cache
		err := cacheService.SetUser(ctx, user)
		assert.NoError(t, err)

		// Get user from cache
		cachedUser, err := cacheService.GetUser(ctx, user.ID)
		assert.NoError(t, err)
		assert.NotNil(t, cachedUser)
		assert.Equal(t, user.ID, cachedUser.ID)
		assert.Equal(t, user.Email, cachedUser.Email)
	})

	t.Run("Invalidate User Cache", func(t *testing.T) {
		ctx := context.Background()
		user := &domain.User{
			ID:    2,
			Name:  "User to Invalidate",
			Email: "invalidate@example.com",
		}

		// Set and invalidate
		err := cacheService.SetUser(ctx, user)
		require.NoError(t, err)

		err = cacheService.InvalidateUser(ctx, user.ID)
		assert.NoError(t, err)

		// Should be cache miss
		_, err = cacheService.GetUser(ctx, user.ID)
		assert.Error(t, err)
	})
}

func TestCacheService_CourseListOperations(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	cacheService := service.NewCacheService(redisClient)

	t.Run("Set and Get Course List", func(t *testing.T) {
		ctx := context.Background()
		courses := []*domain.Course{
			{ID: 1, Title: "Course 1"},
			{ID: 2, Title: "Course 2"},
		}

		limit := 20
		offset := 0

		// Set course list
		err := cacheService.SetCourseList(ctx, limit, offset, courses)
		assert.NoError(t, err)

		// Get course list
		cachedCourses, err := cacheService.GetCourseList(ctx, limit, offset)
		assert.NoError(t, err)
		assert.NotNil(t, cachedCourses)
		assert.Len(t, cachedCourses, 2)
	})

	t.Run("Invalidate All Course Lists", func(t *testing.T) {
		ctx := context.Background()
		courses := []*domain.Course{
			{ID: 3, Title: "Course 3"},
		}

		// Set multiple course lists
		cacheService.SetCourseList(ctx, 10, 0, courses)
		cacheService.SetCourseList(ctx, 20, 0, courses)
		cacheService.SetCourseList(ctx, 10, 10, courses)

		// Invalidate all
		err := cacheService.InvalidateAllCourseLists(ctx)
		assert.NoError(t, err)

		// All should be cache miss
		_, err = cacheService.GetCourseList(ctx, 10, 0)
		assert.Error(t, err)
		_, err = cacheService.GetCourseList(ctx, 20, 0)
		assert.Error(t, err)
	})
}

func TestCacheService_InvalidateAll(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	cacheService := service.NewCacheService(redisClient)

	t.Run("Invalidate All Caches", func(t *testing.T) {
		ctx := context.Background()

		// Set various cache entries
		course := &domain.Course{ID: 1, Title: "Course"}
		user := &domain.User{ID: 1, Name: "User"}
		courses := []*domain.Course{{ID: 1}}

		cacheService.SetCourse(ctx, course)
		cacheService.SetUser(ctx, user)
		cacheService.SetCourseList(ctx, 20, 0, courses)

		// Invalidate all
		err := cacheService.InvalidateAll(ctx)
		assert.NoError(t, err)

		// All should be cache miss
		_, err = cacheService.GetCourse(ctx, 1)
		assert.Error(t, err)
		_, err = cacheService.GetUser(ctx, 1)
		assert.Error(t, err)
		_, err = cacheService.GetCourseList(ctx, 20, 0)
		assert.Error(t, err)
	})
}

func TestCacheService_EdgeCases(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	redisClient := cache.NewClient(redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	}))

	cacheService := service.NewCacheService(redisClient)

	t.Run("Cache Expiration", func(t *testing.T) {
		ctx := context.Background()
		course := &domain.Course{ID: 100, Title: "Expiring Course"}

		// Set course
		err := cacheService.SetCourse(ctx, course)
		require.NoError(t, err)

		// Fast forward time in miniredis
		mr.FastForward(16 * time.Minute) // Course cache TTL is 15 minutes

		// Should be expired
		_, err = cacheService.GetCourse(ctx, 100)
		assert.Error(t, err)
	})

	t.Run("Concurrent Cache Access", func(t *testing.T) {
		ctx := context.Background()
		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func(id int64) {
				course := &domain.Course{ID: id, Title: "Concurrent Course"}
				cacheService.SetCourse(ctx, course)
				cacheService.GetCourse(ctx, id)
				done <- true
			}(int64(200 + i))
		}

		for i := 0; i < 10; i++ {
			<-done
		}
	})

	t.Run("Empty Course List", func(t *testing.T) {
		ctx := context.Background()
		emptyCourses := []*domain.Course{}

		err := cacheService.SetCourseList(ctx, 20, 0, emptyCourses)
		assert.NoError(t, err)

		cachedCourses, err := cacheService.GetCourseList(ctx, 20, 0)
		assert.NoError(t, err)
		assert.Empty(t, cachedCourses)
	})
}
