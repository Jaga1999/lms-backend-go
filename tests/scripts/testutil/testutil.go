// Package testutil provides common utilities for test scripts
package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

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

func NewTestSummary() *TestSummary {
	return &TestSummary{
		Timestamp:   time.Now().Format("2006-01-02 15:04:05"),
		TestResults: []TestResult{},
	}
}

func (s *TestSummary) TestRoute(name, method, url string, body interface{}, headers map[string]string, expectedStatus int, role string) map[string]interface{} {
	fmt.Printf("TEST: [%s] %s %s - Expecting %d (%s)...", role, method, url, expectedStatus, name)

	var reqBody io.Reader
	if body != nil {
		jsonData, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		fmt.Printf(" [ERROR] %v\n", err)
		s.recordTest(name, method, url, expectedStatus, 0, false, role)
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
		s.recordTest(name, method, url, expectedStatus, 0, false, role)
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

	s.recordTest(name, method, url, expectedStatus, actualStatus, passed, role)

	if passed && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var result map[string]interface{}
		bodyBytes, _ := io.ReadAll(resp.Body)
		json.Unmarshal(bodyBytes, &result)
		return result
	}

	return nil
}

func (s *TestSummary) recordTest(name, method, url string, expectedStatus, actualStatus int, passed bool, role string) {
	s.TotalTests++
	if passed {
		s.PassedTests++
	} else {
		s.FailedTests++
	}
	s.TestResults = append(s.TestResults, TestResult{
		Name:           name,
		Method:         method,
		URL:            url,
		ExpectedStatus: expectedStatus,
		ActualStatus:   actualStatus,
		Passed:         passed,
		Role:           role,
	})
}

func (s *TestSummary) SaveResults(testName, subdir string) {
	jsonDir := filepath.Join("tests", "scripts", "json", subdir)
	os.MkdirAll(jsonDir, 0755)

	filename := filepath.Join(jsonDir, fmt.Sprintf("%s_%s.json", testName, time.Now().Format("20060102_150405")))
	data, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile(filename, data, 0644)
	fmt.Printf("\nResults saved to: %s\n", filename)
}

func (s *TestSummary) PrintSummary() {
	fmt.Printf("\nTotal Tests: %d | Passed: %d | Failed: %d\n", s.TotalTests, s.PassedTests, s.FailedTests)
}

func (s *TestSummary) ExitIfFailed() {
	if s.FailedTests > 0 {
		os.Exit(1)
	}
}
