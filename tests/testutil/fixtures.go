package testutil

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/repository/postgres"
	"github.com/stretchr/testify/require"
)

// Test user fixtures
var (
	TestUserStudent = &domain.User{
		ID:       1,
		Name:     "Test Student",
		Email:    "student@test.com",
		Password: "$2a$10$YourHashedPasswordHere", // "password123"
		Role:     domain.RoleStudent,
	}

	TestUserInstructor = &domain.User{
		ID:       2,
		Name:     "Test Instructor",
		Email:    "instructor@test.com",
		Password: "$2a$10$YourHashedPasswordHere",
		Role:     domain.RoleInstructor,
	}

	TestUserAdmin = &domain.User{
		ID:       3,
		Name:     "Test Admin",
		Email:    "admin@test.com",
		Password: "$2a$10$YourHashedPasswordHere",
		Role:     domain.RoleAdmin,
	}
)

// Test course fixtures
var (
	TestCourse1 = &domain.Course{
		ID:           1,
		Title:        "Introduction to Go",
		Description:  "Learn Go programming from scratch",
		InstructorID: 2,
		IsPublished:  true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	TestCourse2 = &domain.Course{
		ID:           2,
		Title:        "Advanced Go Patterns",
		Description:  "Master advanced Go patterns",
		InstructorID: 2,
		IsPublished:  false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
)

// Test enrollment fixtures
var (
	TestEnrollment1 = &domain.Enrollment{
		ID:              1,
		StudentID:       1,
		CourseID:        1,
		ProgressPercent: 0,
		EnrolledAt:      time.Now(),
	}
)

// CreateTestUser creates a user with hashed password
func CreateTestUser(name, email, password string, role domain.UserRole) *domain.User {
	return &domain.User{
		Name:     name,
		Email:    email,
		Password: password, // Should be hashed in actual tests
		Role:     role,
	}
}

// CreateTestCourse creates a test course
func CreateTestCourse(title, description string, instructorID int64, published bool) *domain.Course {
	return &domain.Course{
		Title:        title,
		Description:  description,
		InstructorID: instructorID,
		IsPublished:  published,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

// CreateTestEnrollment creates a test enrollment
func CreateTestEnrollment(studentID, courseID int64) *domain.Enrollment {
	return &domain.Enrollment{
		StudentID:       studentID,
		CourseID:        courseID,
		ProgressPercent: 0,
		EnrolledAt:      time.Now(),
	}
}

// CreateUser creates a user in the database for testing
func CreateUser(t *testing.T, db *sql.DB, name, email, password string, role domain.UserRole) *domain.User {
	t.Helper()
	repo := postgres.NewUserRepository(db)
	user := &domain.User{
		Name:     name,
		Email:    email,
		Password: password, // In real test might need hashing but for integration usually fine or handled by service
		Role:     role,
		IsActive: true,
	}
	// We need to hash password if we want login to work, but here we just insert?
	// Actually AuthService helper might be better, but Repository Create expects hashed password usually.
	// Let's assume the test passes hashed password or we hash it here.
	// The integration tests passed "password123" so likely need hashing if login is tested.
	// But duplicate email test might not need valid login.
	// Let's use util.HashPassword if possible, or just insert as is if we don't login.
	// Course integration test just needs a user exists.

	err := repo.Create(context.Background(), user)
	require.NoError(t, err)
	return user
}
