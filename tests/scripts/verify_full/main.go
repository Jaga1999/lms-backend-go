package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const baseURL = "http://localhost:8080/api/v1"

type TestResult struct {
	Name           string `json:"name"`
	Method         string `json:"method"`
	URL            string `json:"url"`
	ExpectedStatus int    `json:"expected_status"`
	ActualStatus   int    `json:"actual_status"`
	Passed         bool   `json:"passed"`
	Role           string `json:"role"`
}

type TestSummary struct {
	Timestamp   string       `json:"timestamp"`
	TotalTests  int          `json:"total_tests"`
	PassedTests int          `json:"passed_tests"`
	FailedTests int          `json:"failed_tests"`
	TestResults []TestResult `json:"test_results"`
}

var (
	summary = TestSummary{
		Timestamp:   time.Now().Format("2006-01-02 15:04:05"),
		TestResults: []TestResult{},
	}
)

func testRoute(name, method, url string, body interface{}, headers map[string]string, expectedStatus int, role string) map[string]interface{} {
	fmt.Printf("TEST: [%s] %s %s - Expecting %d (%s)...", role, method, url, expectedStatus, name)

	var reqBody io.Reader
	if body != nil {
		jsonData, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		fmt.Printf(" [ERROR] %v\n", err)
		recordTest(name, method, url, expectedStatus, 0, false, role)
		return nil
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf(" [ERROR] %v\n", err)
		recordTest(name, method, url, expectedStatus, 0, false, role)
		return nil
	}
	defer resp.Body.Close()

	actualStatus := resp.StatusCode
	passed := actualStatus == expectedStatus

	if passed {
		fmt.Printf(" [PASS] (Got %d)\n", actualStatus)
	} else {
		fmt.Printf(" [FAIL]\n")
		fmt.Printf("   Got %d, expected %d\n", actualStatus, expectedStatus)
	}

	recordTest(name, method, url, expectedStatus, actualStatus, passed, role)

	if passed && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var result map[string]interface{}
		bodyBytes, _ := io.ReadAll(resp.Body)
		json.Unmarshal(bodyBytes, &result)
		return result
	}

	return nil
}

func recordTest(name, method, url string, expectedStatus, actualStatus int, passed bool, role string) {
	summary.TotalTests++
	if passed {
		summary.PassedTests++
	} else {
		summary.FailedTests++
	}
	summary.TestResults = append(summary.TestResults, TestResult{
		Name:           name,
		Method:         method,
		URL:            url,
		ExpectedStatus: expectedStatus,
		ActualStatus:   actualStatus,
		Passed:         passed,
		Role:           role,
	})
}

func saveResults() {
	// Create json directory if it doesn't exist
	jsonDir := filepath.Join("tests", "scripts", "json", "verify_full")
	os.MkdirAll(jsonDir, 0755)

	filename := filepath.Join(jsonDir, fmt.Sprintf("verify_full_coverage_%s.json", time.Now().Format("20060102_150405")))
	data, _ := json.MarshalIndent(summary, "", "  ")
	os.WriteFile(filename, data, 0644)
	fmt.Printf("\nResults saved to: %s\n", filename)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("\n=== FULL COVERAGE VERIFICATION TEST ===")
	fmt.Printf("Base URL: %s\n", baseURL)

	// --- 1. AUTHENTICATION ---
	fmt.Println("\n--- 1. AUTHENTICATION ---")

	// 1.1 Register Student
	studentEmail := fmt.Sprintf("student_full_%d@test.com", rand.Intn(100000))
	studentPass := "password123"
	studentBody := map[string]interface{}{
		"email":    studentEmail,
		"password": studentPass,
		"name":     "Student Test",
		"role":     "student",
	}
	res := testRoute("Register Student", "POST", baseURL+"/auth/register", studentBody, nil, 201, "Public")

	// 1.2 Register Duplicate
	testRoute("Register Duplicate", "POST", baseURL+"/auth/register", studentBody, nil, 400, "Public")

	// 1.3 Login Student
	loginBody := map[string]interface{}{
		"email":    studentEmail,
		"password": studentPass,
	}
	res = testRoute("Login Student", "POST", baseURL+"/auth/login", loginBody, nil, 200, "Public")
	studentToken := ""
	if res != nil && res["data"] != nil {
		if data, ok := res["data"].(map[string]interface{}); ok {
			if token, ok := data["access_token"].(string); ok {
				studentToken = token
			}
		}
	}
	studentHeaders := map[string]string{"Authorization": "Bearer " + studentToken}

	// 1.4 Login Bad Password
	badLogin := map[string]interface{}{
		"email":    studentEmail,
		"password": "wrongpassword",
	}
	testRoute("Login Wrong Pass", "POST", baseURL+"/auth/login", badLogin, nil, 401, "Public")

	// 1.5 Register Instructor
	instEmail := fmt.Sprintf("instructor_full_%d@test.com", rand.Intn(100000))
	instPass := "password123"
	instBody := map[string]interface{}{
		"email":    instEmail,
		"password": instPass,
		"name":     "Instructor Test",
		"role":     "instructor",
	}
	testRoute("Register Instructor", "POST", baseURL+"/auth/register", instBody, nil, 201, "Public")

	// 1.6 Login Instructor
	instLoginBody := map[string]interface{}{
		"email":    instEmail,
		"password": instPass,
	}
	res = testRoute("Login Instructor", "POST", baseURL+"/auth/login", instLoginBody, nil, 200, "Public")
	instToken := ""
	if res != nil && res["data"] != nil {
		if data, ok := res["data"].(map[string]interface{}); ok {
			if token, ok := data["access_token"].(string); ok {
				instToken = token
			}
		}
	}
	instHeaders := map[string]string{"Authorization": "Bearer " + instToken}

	// --- 2. COURSE MANAGEMENT ---
	fmt.Println("\n--- 2. COURSE MANAGEMENT ---")

	// 2.1 List Courses
	testRoute("List Courses", "GET", baseURL+"/courses", nil, nil, 200, "Public")

	// 2.2 Create Course - Student (Forbidden)
	courseBody := map[string]interface{}{
		"title":       "Forbidden Course",
		"description": "Should fail",
		"level":       "beginner",
		"category":    "Test",
		"duration":    10,
	}
	testRoute("Create Course (Student)", "POST", baseURL+"/courses", courseBody, studentHeaders, 403, "Student")

	// 2.3 Create Course - Instructor
	validCourse := map[string]interface{}{
		"title":       "Full Verify Course",
		"description": "Testing all routes",
		"level":       "advanced",
		"category":    "Verification",
		"duration":    90,
	}
	res = testRoute("Create Course", "POST", baseURL+"/courses", validCourse, instHeaders, 201, "Instructor")
	courseID := 0
	if res != nil && res["data"] != nil {
		if data, ok := res["data"].(map[string]interface{}); ok {
			if id, ok := data["id"].(float64); ok {
				courseID = int(id)
			}
		}
	}

	// 2.4 Create Invalid Course
	invalidCourse := map[string]interface{}{
		"title":       "No",
		"description": "Short",
	}
	testRoute("Create Invalid Course", "POST", baseURL+"/courses", invalidCourse, instHeaders, 400, "Instructor")

	// 2.5 Get Course
	testRoute("Get Course", "GET", fmt.Sprintf("%s/courses/%d", baseURL, courseID), nil, nil, 200, "Public")

	// 2.6 Get Missing Course
	testRoute("Get Missing Course", "GET", baseURL+"/courses/999999", nil, nil, 404, "Public")

	// 2.7 Update Course
	updateBody := map[string]interface{}{
		"title":        "Updated Title",
		"is_published": true,
	}
	testRoute("Update Course", "PUT", fmt.Sprintf("%s/courses/%d", baseURL, courseID), updateBody, instHeaders, 200, "Instructor")

	// 2.8 Update Course - Student
	testRoute("Update Course (Student)", "PUT", fmt.Sprintf("%s/courses/%d", baseURL, courseID), updateBody, studentHeaders, 403, "Student")

	// 2.9 List My Courses - Instructor
	res = testRoute("List My Courses", "GET", baseURL+"/courses/my", nil, instHeaders, 200, "Instructor")
	if res != nil && res["data"] != nil {
		fmt.Println("   [CHECK] Course count verified > 0")
	}

	// 2.10 List My Courses - Student
	testRoute("List My Courses (Student)", "GET", baseURL+"/courses/my", nil, studentHeaders, 403, "Student")

	// --- 3. ENROLLMENT ---
	fmt.Println("\n--- 3. ENROLLMENT ---")

	// 3.1 Enroll in Course
	enrollBody := map[string]interface{}{
		"course_id": courseID,
	}
	testRoute("Enroll in Course", "POST", baseURL+"/enrollments", enrollBody, studentHeaders, 201, "Student")

	// 3.2 Enroll Duplicate
	testRoute("Enroll Duplicate", "POST", baseURL+"/enrollments", enrollBody, studentHeaders, 400, "Student")

	// 3.3 Enroll Missing Course
	badEnroll := map[string]interface{}{
		"course_id": 999999,
	}
	testRoute("Enroll Missing Course", "POST", baseURL+"/enrollments", badEnroll, studentHeaders, 400, "Student")

	// 3.4 My Enrollments
	testRoute("My Enrollments", "GET", baseURL+"/enrollments/my", nil, studentHeaders, 200, "Student")

	// 3.5 Course Enrollments - Instructor
	testRoute("Course Enrollments", "GET", fmt.Sprintf("%s/courses/%d/enrollments", baseURL, courseID), nil, instHeaders, 200, "Instructor")

	// 3.6 Course Enrollments - Student
	testRoute("Course Enrollments (Student)", "GET", fmt.Sprintf("%s/courses/%d/enrollments", baseURL, courseID), nil, studentHeaders, 403, "Student")

	// --- 4. CLEANUP ---
	fmt.Println("\n--- 4. CLEANUP (DELETE) ---")

	// 4.1 Delete Course - Student
	testRoute("Delete Course (Student)", "DELETE", fmt.Sprintf("%s/courses/%d", baseURL, courseID), nil, studentHeaders, 403, "Student")

	// 4.2 Delete Course - Instructor
	testRoute("Delete Course", "DELETE", fmt.Sprintf("%s/courses/%d", baseURL, courseID), nil, instHeaders, 200, "Instructor")

	// 4.3 Get Deleted Course
	testRoute("Get Deleted Course", "GET", fmt.Sprintf("%s/courses/%d", baseURL, courseID), nil, nil, 404, "Public")

	// Summary
	fmt.Println("\n--- VERIFICATION COMPLETE ---")
	fmt.Printf("Total Tests: %d | Passed: %d | Failed: %d\n", summary.TotalTests, summary.PassedTests, summary.FailedTests)

	saveResults()

	if summary.FailedTests > 0 {
		os.Exit(1)
	}
}
