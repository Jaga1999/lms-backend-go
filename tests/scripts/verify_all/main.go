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

	fmt.Println("\n=== VERIFY ALL TEST ===")
	fmt.Printf("Base URL: %s\n", baseURL)

	// Register and login student
	studentEmail := fmt.Sprintf("student_%d@test.com", rand.Intn(100000))
	studentPass := "password123"
	studentBody := map[string]interface{}{
		"email":    studentEmail,
		"password": studentPass,
		"name":     "Test Student",
		"role":     "student",
	}

	fmt.Println("\n--- AUTHENTICATION ---")
	summary.TestRoute("Register Student", "POST", baseURL+"/auth/register", studentBody, nil, 201, "Public")

	loginBody := map[string]interface{}{
		"email":    studentEmail,
		"password": studentPass,
	}
	res := summary.TestRoute("Login Student", "POST", baseURL+"/auth/login", loginBody, nil, 200, "Public")

	studentToken := ""
	if res != nil && res["data"] != nil {
		if data, ok := res["data"].(map[string]interface{}); ok {
			if token, ok := data["access_token"].(string); ok {
				studentToken = token
			}
		}
	}
	studentHeaders := map[string]string{"Authorization": "Bearer " + studentToken}

	// Register and login instructor
	instEmail := fmt.Sprintf("instructor_%d@test.com", rand.Intn(100000))
	instPass := "password123"
	instBody := map[string]interface{}{
		"email":    instEmail,
		"password": instPass,
		"name":     "Test Instructor",
		"role":     "instructor",
	}

	summary.TestRoute("Register Instructor", "POST", baseURL+"/auth/register", instBody, nil, 201, "Public")

	instLoginBody := map[string]interface{}{
		"email":    instEmail,
		"password": instPass,
	}
	res = summary.TestRoute("Login Instructor", "POST", baseURL+"/auth/login", instLoginBody, nil, 200, "Public")

	instToken := ""
	if res != nil && res["data"] != nil {
		if data, ok := res["data"].(map[string]interface{}); ok {
			if token, ok := data["access_token"].(string); ok {
				instToken = token
			}
		}
	}
	instHeaders := map[string]string{"Authorization": "Bearer " + instToken}

	// Course operations
	fmt.Println("\n--- COURSE OPERATIONS ---")
	summary.TestRoute("List Courses", "GET", baseURL+"/courses", nil, nil, 200, "Public")

	courseBody := map[string]interface{}{
		"title":        "Test Course",
		"description":  "Test Description",
		"level":        "beginner",
		"category":     "Test",
		"duration":     60,
		"is_published": true,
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
		summary.TestRoute("Get Course", "GET", fmt.Sprintf("%s/courses/%d", baseURL, courseID), nil, nil, 200, "Public")

		// Enrollment
		fmt.Println("\n--- ENROLLMENT ---")
		enrollBody := map[string]interface{}{"course_id": courseID}
		summary.TestRoute("Enroll in Course", "POST", baseURL+"/enrollments", enrollBody, studentHeaders, 201, "Student")
		summary.TestRoute("My Enrollments", "GET", baseURL+"/enrollments/my", nil, studentHeaders, 200, "Student")

		// Cleanup
		fmt.Println("\n--- CLEANUP ---")
		summary.TestRoute("Delete Course", "DELETE", fmt.Sprintf("%s/courses/%d", baseURL, courseID), nil, instHeaders, 200, "Instructor")
	}

	fmt.Println("\n--- VERIFICATION COMPLETE ---")
	summary.PrintSummary()
	summary.SaveResults("verify_all", "verify")
	summary.ExitIfFailed()
}
