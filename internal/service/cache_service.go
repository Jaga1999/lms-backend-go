package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/pkg/cache"
	"github.com/Jaga1999/lms-backend/pkg/logger"
	"go.uber.org/zap"
)

// CacheService implements cache-aside pattern
type CacheService struct {
	redis *cache.RedisClient
}

// NewCacheService creates a new cache service
func NewCacheService(redis *cache.RedisClient) *CacheService {
	return &CacheService{redis: redis}
}

// Cache TTLs
const (
	CourseCacheTTL = 15 * time.Minute
	UserCacheTTL   = 30 * time.Minute
	ListCacheTTL   = 5 * time.Minute
)

// GetCourse gets a course from cache or returns nil
func (s *CacheService) GetCourse(ctx context.Context, id int64) (*domain.Course, error) {
	key := fmt.Sprintf("course:%d", id)
	data, err := s.redis.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var course domain.Course
	if err := json.Unmarshal([]byte(data), &course); err != nil {
		logger.Warn("Failed to unmarshal cached course", zap.Error(err))
		return nil, err
	}

	logger.Debug("Cache hit for course", zap.Int64("id", id))
	return &course, nil
}

// SetCourse caches a course
func (s *CacheService) SetCourse(ctx context.Context, course *domain.Course) error {
	key := fmt.Sprintf("course:%d", course.ID)
	data, err := json.Marshal(course)
	if err != nil {
		return err
	}

	if err := s.redis.Set(ctx, key, string(data), CourseCacheTTL); err != nil {
		logger.Warn("Failed to cache course", zap.Error(err))
		return err
	}

	logger.Debug("Cached course", zap.Int64("id", course.ID))
	return nil
}

// InvalidateCourse removes a course from cache
func (s *CacheService) InvalidateCourse(ctx context.Context, id int64) error {
	key := fmt.Sprintf("course:%d", id)
	if err := s.redis.Delete(ctx, key); err != nil {
		logger.Warn("Failed to invalidate course cache", zap.Error(err))
		return err
	}

	logger.Debug("Invalidated course cache", zap.Int64("id", id))
	return nil
}

// GetUser gets a user from cache or returns nil
func (s *CacheService) GetUser(ctx context.Context, id int64) (*domain.User, error) {
	key := fmt.Sprintf("user:%d", id)
	data, err := s.redis.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var user domain.User
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		logger.Warn("Failed to unmarshal cached user", zap.Error(err))
		return nil, err
	}

	logger.Debug("Cache hit for user", zap.Int64("id", id))
	return &user, nil
}

// SetUser caches a user
func (s *CacheService) SetUser(ctx context.Context, user *domain.User) error {
	key := fmt.Sprintf("user:%d", user.ID)
	data, err := json.Marshal(user)
	if err != nil {
		return err
	}

	if err := s.redis.Set(ctx, key, string(data), UserCacheTTL); err != nil {
		logger.Warn("Failed to cache user", zap.Error(err))
		return err
	}

	logger.Debug("Cached user", zap.Int64("id", user.ID))
	return nil
}

// InvalidateUser removes a user from cache
func (s *CacheService) InvalidateUser(ctx context.Context, id int64) error {
	key := fmt.Sprintf("user:%d", id)
	if err := s.redis.Delete(ctx, key); err != nil {
		logger.Warn("Failed to invalidate user cache", zap.Error(err))
		return err
	}

	logger.Debug("Invalidated user cache", zap.Int64("id", id))
	return nil
}

// GetCourseList gets a cached course list
func (s *CacheService) GetCourseList(ctx context.Context, page, limit int) ([]*domain.Course, error) {
	key := fmt.Sprintf("courses:list:%d:%d", page, limit)
	data, err := s.redis.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	var courses []*domain.Course
	if err := json.Unmarshal([]byte(data), &courses); err != nil {
		logger.Warn("Failed to unmarshal cached course list", zap.Error(err))
		return nil, err
	}

	logger.Debug("Cache hit for course list", zap.Int("page", page), zap.Int("limit", limit))
	return courses, nil
}

// SetCourseList caches a course list
func (s *CacheService) SetCourseList(ctx context.Context, page, limit int, courses []*domain.Course) error {
	key := fmt.Sprintf("courses:list:%d:%d", page, limit)
	data, err := json.Marshal(courses)
	if err != nil {
		return err
	}

	if err := s.redis.Set(ctx, key, string(data), ListCacheTTL); err != nil {
		logger.Warn("Failed to cache course list", zap.Error(err))
		return err
	}

	logger.Debug("Cached course list", zap.Int("page", page), zap.Int("limit", limit))
	return nil
}

// InvalidateAllCourseLists invalidates all course list caches
func (s *CacheService) InvalidateAllCourseLists(ctx context.Context) error {
	pattern := "courses:list:*"
	keys, err := s.redis.Keys(ctx, pattern)
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		if err := s.redis.Delete(ctx, keys...); err != nil {
			logger.Warn("Failed to invalidate course lists", zap.Error(err))
			return err
		}
	}

	logger.Debug("Invalidated all course lists", zap.Int("count", len(keys)))
	return nil
}

// InvalidateAll clears all caches (use with caution!)
func (s *CacheService) InvalidateAll(ctx context.Context) error {
	if err := s.redis.FlushDB(ctx); err != nil {
		logger.Error("Failed to flush cache", zap.Error(err))
		return err
	}

	logger.Warn("Flushed all caches")
	return nil
}
