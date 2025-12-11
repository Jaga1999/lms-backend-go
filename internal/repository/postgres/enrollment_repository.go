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

type enrollmentRepository struct {
	db *sql.DB
}

func NewEnrollmentRepository(db *sql.DB) repository.EnrollmentRepository {
	return &enrollmentRepository{db: db}
}

func (r *enrollmentRepository) Create(ctx context.Context, enrollment *domain.Enrollment) error {
	query := `
		INSERT INTO enrollments (student_id, course_id, enrolled_at, progress_percent)
		VALUES ($1, $2, $3, $4)
		RETURNING id, enrolled_at
	`
	now := time.Now()
	return r.db.QueryRowContext(ctx, query, enrollment.StudentID, enrollment.CourseID, now, 0).
		Scan(&enrollment.ID, &enrollment.EnrolledAt)
}

func (r *enrollmentRepository) GetByID(ctx context.Context, id int64) (*domain.Enrollment, error) {
	query := `SELECT id, student_id, course_id, enrolled_at, completed_at, progress_percent, last_accessed_at FROM enrollments WHERE id = $1`
	enrollment := &domain.Enrollment{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&enrollment.ID, &enrollment.StudentID, &enrollment.CourseID, &enrollment.EnrolledAt,
		&enrollment.CompletedAt, &enrollment.ProgressPercent, &enrollment.LastAccessedAt,
	)
	if err == sql.ErrNoRows {
		return nil, errors.New("enrollment not found")
	}
	return enrollment, err
}

func (r *enrollmentRepository) GetByStudentAndCourse(ctx context.Context, studentID, courseID int64) (*domain.Enrollment, error) {
	query := `SELECT id, student_id, course_id, enrolled_at, completed_at, progress_percent, last_accessed_at FROM enrollments WHERE student_id = $1 AND course_id = $2`
	enrollment := &domain.Enrollment{}
	err := r.db.QueryRowContext(ctx, query, studentID, courseID).Scan(
		&enrollment.ID, &enrollment.StudentID, &enrollment.CourseID, &enrollment.EnrolledAt,
		&enrollment.CompletedAt, &enrollment.ProgressPercent, &enrollment.LastAccessedAt,
	)
	if err == sql.ErrNoRows {
		return nil, errors.New("enrollment not found")
	}
	return enrollment, err
}

func (r *enrollmentRepository) Update(ctx context.Context, enrollment *domain.Enrollment) error {
	query := `UPDATE enrollments SET progress_percent = $1, completed_at = $2, last_accessed_at = $3 WHERE id = $4`
	_, err := r.db.ExecContext(ctx, query, enrollment.ProgressPercent, enrollment.CompletedAt, time.Now(), enrollment.ID)
	return err
}

func (r *enrollmentRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM enrollments WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *enrollmentRepository) ListByStudent(ctx context.Context, studentID int64, limit, offset int) ([]*domain.Enrollment, error) {
	query := `SELECT id, student_id, course_id, enrolled_at, completed_at, progress_percent, last_accessed_at FROM enrollments WHERE student_id = $1 ORDER BY enrolled_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, query, studentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanRows(rows)
}

func (r *enrollmentRepository) ListByCourse(ctx context.Context, courseID int64, limit, offset int) ([]*domain.Enrollment, error) {
	query := `SELECT id, student_id, course_id, enrolled_at, completed_at, progress_percent, last_accessed_at FROM enrollments WHERE course_id = $1 ORDER BY enrolled_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, query, courseID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanRows(rows)
}

func (r *enrollmentRepository) ListByStudentWithFilters(ctx context.Context, studentID int64, req *domain.ListEnrollmentsRequest) ([]*domain.Enrollment, error) {
	query, args := r.buildFilterQuery(req, studentID, 0, false)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanRows(rows)
}

func (r *enrollmentRepository) ListByCourseWithFilters(ctx context.Context, courseID int64, req *domain.ListEnrollmentsRequest) ([]*domain.Enrollment, error) {
	query, args := r.buildFilterQuery(req, 0, courseID, false)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanRows(rows)
}

func (r *enrollmentRepository) CountByStudent(ctx context.Context, studentID int64, req *domain.ListEnrollmentsRequest) (int64, error) {
	query, args := r.buildFilterQuery(req, studentID, 0, true)
	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *enrollmentRepository) CountByCourse(ctx context.Context, courseID int64, req *domain.ListEnrollmentsRequest) (int64, error) {
	query, args := r.buildFilterQuery(req, 0, courseID, true)
	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *enrollmentRepository) Count(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM enrollments`
	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

// buildFilterQuery builds a dynamic SQL query based on filters
func (r *enrollmentRepository) buildFilterQuery(req *domain.ListEnrollmentsRequest, studentID, courseID int64, countOnly bool) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	// Base query
	var query strings.Builder
	if countOnly {
		query.WriteString("SELECT COUNT(*) FROM enrollments")
	} else {
		query.WriteString("SELECT id, student_id, course_id, enrolled_at, completed_at, progress_percent, last_accessed_at FROM enrollments")
	}

	// Add student or course filter
	if studentID > 0 {
		conditions = append(conditions, fmt.Sprintf("student_id = $%d", argIndex))
		args = append(args, studentID)
		argIndex++
	}
	if courseID > 0 {
		conditions = append(conditions, fmt.Sprintf("course_id = $%d", argIndex))
		args = append(args, courseID)
		argIndex++
	}

	// Apply progress filters
	if req.ProgressMin != nil {
		conditions = append(conditions, fmt.Sprintf("progress_percent >= $%d", argIndex))
		args = append(args, *req.ProgressMin)
		argIndex++
	}
	if req.ProgressMax != nil {
		conditions = append(conditions, fmt.Sprintf("progress_percent <= $%d", argIndex))
		args = append(args, *req.ProgressMax)
		argIndex++
	}

	// Apply date filters
	if req.DateFrom != nil && *req.DateFrom != "" {
		conditions = append(conditions, fmt.Sprintf("enrolled_at >= $%d", argIndex))
		args = append(args, *req.DateFrom)
		argIndex++
	}
	if req.DateTo != nil && *req.DateTo != "" {
		conditions = append(conditions, fmt.Sprintf("enrolled_at <= $%d", argIndex))
		args = append(args, *req.DateTo)
		argIndex++
	}

	// Apply completed filter
	if req.Completed != nil {
		if *req.Completed {
			conditions = append(conditions, "completed_at IS NOT NULL")
		} else {
			conditions = append(conditions, "completed_at IS NULL")
		}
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

func (r *enrollmentRepository) scanRows(rows *sql.Rows) ([]*domain.Enrollment, error) {
	var enrollments []*domain.Enrollment
	for rows.Next() {
		enrollment := &domain.Enrollment{}
		err := rows.Scan(&enrollment.ID, &enrollment.StudentID, &enrollment.CourseID, &enrollment.EnrolledAt,
			&enrollment.CompletedAt, &enrollment.ProgressPercent, &enrollment.LastAccessedAt)
		if err != nil {
			return nil, err
		}
		enrollments = append(enrollments, enrollment)
	}
	return enrollments, rows.Err()
}
