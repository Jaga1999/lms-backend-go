package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/Jaga1999/lms-backend/tests/scripts/testutil"
)

const baseURL = "http://localhost:8080/api/v1"

func main() {
	rand.Seed(time.Now().UnixNano())
	summary := testutil.NewTestSummary()

	fmt.Println("\n=== VERIFY INSTRUCTOR TEST ===")
	fmt.Printf("Base URL: %s\n", baseURL)

	// Register and login instructor
	fmt.Println("\n--- AUTHENTICATION ---")
	instEmail := fmt.Sprintf("instructor_%d@test.com", rand.Intn(100000))
	instPass := "password123"
	instBody := map[string]interface{}{
		"email":    instEmail,
		"password": instPass,
		"name":     "Test Instructor",
		"role":     "instructor",
	}

	summary.TestRoute("Register Instructor", "POST", baseURL+"/auth/register", instBody, nil, 201, "Public")

	loginBody := map[string]interface{}{
		"email":    instEmail,
		"password": instPass,
	}
	res := summary.TestRoute("Login Instructor", "POST", baseURL+"/auth/login", loginBody, nil, 200, "Public")

	instToken := ""
	if res != nil && res["data"] != nil {
		if data, ok := res["data"].(map[string]interface{}); ok {
			if token, ok := data["access_token"].(string); ok {
				instToken = token
			}
		}
	}
	instHeaders := map[string]string{"Authorization": "Bearer " + instToken}

	// Instructor operations
	fmt.Println("\n--- INSTRUCTOR OPERATIONS ---")

	// Create course
	courseBody := map[string]interface{}{
		"title":       "Instructor Test Course",
		"description": "Testing instructor functionality",
		"level":       "intermediate",
		"category":    "Programming",
		"duration":    120,
	}
	res = summary.TestRoute("Create Course", "POST", baseURL+"/courses", courseBody, instHeaders, 201, "Instructor")

	courseID := 0
	if res != nil && res["data"] != nil {
		if data, ok := res["data"].(map[string]interface{}); ok {
			if id, ok := data["id"].(float64); ok {
				courseID = int(id)
			}
		}
	}

	if courseID > 0 {
		// Update course
		updateBody := map[string]interface{}{
			"title":        "Updated Course Title",
			"is_published": true,
		}
		summary.TestRoute("Update Course", "PUT", fmt.Sprintf("%s/courses/%d", baseURL, courseID), updateBody, instHeaders, 200, "Instructor")

		// List my courses
		summary.TestRoute("List My Courses", "GET", baseURL+"/courses/my", nil, instHeaders, 200, "Instructor")

		// Get course enrollments
		summary.TestRoute("Get Course Enrollments", "GET", fmt.Sprintf("%s/courses/%d/enrollments", baseURL, courseID), nil, instHeaders, 200, "Instructor")

		// Delete course
		fmt.Println("\n--- CLEANUP ---")
		summary.TestRoute("Delete Course", "DELETE", fmt.Sprintf("%s/courses/%d", baseURL, courseID), nil, instHeaders, 200, "Instructor")
	}

	fmt.Println("\n--- VERIFICATION COMPLETE ---")
	summary.PrintSummary()
	summary.SaveResults("verify_instructor", "verify")
	summary.ExitIfFailed()
}
