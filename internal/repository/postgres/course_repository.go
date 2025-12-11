package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/repository"
)

type courseRepository struct {
	db *sql.DB
}

// NewCourseRepository creates a new PostgreSQL course repository
func NewCourseRepository(db *sql.DB) repository.CourseRepository {
	return &courseRepository{db: db}
}

func (r *courseRepository) Create(ctx context.Context, course *domain.Course) error {
	query := `
		INSERT INTO courses (title, description, instructor_id, is_published, duration, level, category, thumbnail_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`
	now := time.Now()
	err := r.db.QueryRowContext(
		ctx, query,
		course.Title, course.Description, course.InstructorID, course.IsPublished,
		course.Duration, course.Level, course.Category, course.ThumbnailURL, now, now,
	).Scan(&course.ID, &course.CreatedAt, &course.UpdatedAt)

	return err
}

func (r *courseRepository) GetByID(ctx context.Context, id int64) (*domain.Course, error) {
	query := `
		SELECT id, title, description, instructor_id, is_published, duration, level, category, thumbnail_url, created_at, updated_at
		FROM courses
		WHERE id = $1
	`
	course := &domain.Course{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&course.ID, &course.Title, &course.Description, &course.InstructorID,
		&course.IsPublished, &course.Duration, &course.Level, &course.Category,
		&course.ThumbnailURL, &course.CreatedAt, &course.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("course not found")
	}

	return course, err
}

func (r *courseRepository) Update(ctx context.Context, course *domain.Course) error {
	query := `
		UPDATE courses
		SET title = $1, description = $2, is_published = $3, duration = $4, level = $5, category = $6, thumbnail_url = $7, updated_at = $8
		WHERE id = $9
	`
	_, err := r.db.ExecContext(
		ctx, query,
		course.Title, course.Description, course.IsPublished, course.Duration,
		course.Level, course.Category, course.ThumbnailURL, time.Now(), course.ID,
	)

	return err
}

func (r *courseRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM courses WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *courseRepository) List(ctx context.Context, limit, offset int) ([]*domain.Course, error) {
	query := `
		SELECT id, title, description, instructor_id, is_published, duration, level, category, thumbnail_url, created_at, updated_at
		FROM courses
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	return r.queryMultiple(ctx, query, limit, offset)
}

func (r *courseRepository) ListByInstructor(ctx context.Context, instructorID int64, limit, offset int) ([]*domain.Course, error) {
	query := `
		SELECT id, title, description, instructor_id, is_published, duration, level, category, thumbnail_url, created_at, updated_at
		FROM courses
		WHERE instructor_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, instructorID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanRows(rows)
}

func (r *courseRepository) ListPublished(ctx context.Context, limit, offset int) ([]*domain.Course, error) {
	query := `
		SELECT id, title, description, instructor_id, is_published, duration, level, category, thumbnail_url, created_at, updated_at
		FROM courses
		WHERE is_published = true
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	return r.queryMultiple(ctx, query, limit, offset)
}

func (r *courseRepository) ListWithFilters(ctx context.Context, req *domain.ListCoursesRequest) ([]*domain.Course, error) {
	query, args := r.buildFilterQuery(req, false)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanRows(rows)
}

func (r *courseRepository) Count(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM courses`
	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (r *courseRepository) CountWithFilters(ctx context.Context, req *domain.ListCoursesRequest) (int64, error) {
	query, args := r.buildFilterQuery(req, true)
	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	return count, err
}

// buildFilterQuery builds a dynamic SQL query based on filters
func (r *courseRepository) buildFilterQuery(req *domain.ListCoursesRequest, countOnly bool) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	// Base query
	var query strings.Builder
	if countOnly {
		query.WriteString("SELECT COUNT(*) FROM courses")
	} else {
		query.WriteString("SELECT id, title, description, instructor_id, is_published, duration, level, category, thumbnail_url, created_at, updated_at FROM courses")
	}

	// Apply filters
	if req.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, req.Category)
		argIndex++
	}

	if req.Level != "" {
		conditions = append(conditions, fmt.Sprintf("level = $%d", argIndex))
		args = append(args, req.Level)
		argIndex++
	}

	if req.InstructorID != nil {
		conditions = append(conditions, fmt.Sprintf("instructor_id = $%d", argIndex))
		args = append(args, *req.InstructorID)
		argIndex++
	}

	if req.Published != nil {
		conditions = append(conditions, fmt.Sprintf("is_published = $%d", argIndex))
		args = append(args, *req.Published)
		argIndex++
	}

	// Search functionality
	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex))
		args = append(args, searchPattern)
		argIndex++
	}

	// Add WHERE clause if there are conditions
	if len(conditions) > 0 {
		query.WriteString(" WHERE ")
		query.WriteString(strings.Join(conditions, " AND "))
	}

	// Add sorting and pagination (not for count queries)
	if !countOnly {
		// Sorting
		sortColumn := req.GetSortColumn()
		sortDirection := req.GetSortDirection()
		query.WriteString(fmt.Sprintf(" ORDER BY %s %s", sortColumn, sortDirection))

		// Pagination
		query.WriteString(fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1))
		args = append(args, req.Limit, req.GetOffset())
	}

	return query.String(), args
}

// Helper methods
func (r *courseRepository) queryMultiple(ctx context.Context, query string, args ...interface{}) ([]*domain.Course, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanRows(rows)
}

func (r *courseRepository) scanRows(rows *sql.Rows) ([]*domain.Course, error) {
	var courses []*domain.Course
	for rows.Next() {
		course := &domain.Course{}
		err := rows.Scan(
			&course.ID, &course.Title, &course.Description, &course.InstructorID,
			&course.IsPublished, &course.Duration, &course.Level, &course.Category,
			&course.ThumbnailURL, &course.CreatedAt, &course.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		courses = append(courses, course)
	}

	return courses, rows.Err()
}
