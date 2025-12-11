package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const baseURL = "http://localhost:8080"

type PerformanceResult struct {
	Timestamp          string                       `json:"timestamp"`
	BaselineTests      map[string]int               `json:"baseline_tests"`
	ConcurrencyTests   map[string]ConcurrencyResult `json:"concurrency_tests"`
	CacheEffectiveness CacheResult                  `json:"cache_effectiveness"`
}

type ConcurrencyResult struct {
	TotalRequests      int     `json:"total_requests"`
	SuccessfulRequests int     `json:"successful_requests"`
	FailedRequests     int     `json:"failed_requests"`
	AvgResponseTime    float64 `json:"avg_response_time_ms"`
	RequestsPerSecond  float64 `json:"requests_per_second"`
}

type CacheResult struct {
	CacheMissTime      int     `json:"cache_miss_time_ms"`
	CacheHitAvgTime    float64 `json:"cache_hit_avg_time_ms"`
	ImprovementPercent float64 `json:"improvement_percent"`
}

func measureRequest(url string) (int, error) {
	start := time.Now()
	resp, err := http.Get(url)
	duration := time.Since(start).Milliseconds()
	if resp != nil {
		resp.Body.Close()
	}
	return int(duration), err
}

func concurrentRequests(url string, count int) ConcurrencyResult {
	var wg sync.WaitGroup
	results := make(chan bool, count)
	durations := make(chan int, count)

	start := time.Now()

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			duration, err := measureRequest(url)
			durations <- duration
			results <- (err == nil)
		}()
	}

	wg.Wait()
	close(results)
	close(durations)

	totalDuration := time.Since(start).Seconds()

	successful := 0
	totalTime := 0
	for success := range results {
		if success {
			successful++
		}
	}
	for d := range durations {
		totalTime += d
	}

	avgTime := 0.0
	if successful > 0 {
		avgTime = float64(totalTime) / float64(successful)
	}

	rps := 0.0
	if totalDuration > 0 {
		rps = float64(count) / totalDuration
	}

	return ConcurrencyResult{
		TotalRequests:      count,
		SuccessfulRequests: successful,
		FailedRequests:     count - successful,
		AvgResponseTime:    avgTime,
		RequestsPerSecond:  rps,
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	result := PerformanceResult{
		Timestamp:        time.Now().Format("2006-01-02 15:04:05"),
		BaselineTests:    make(map[string]int),
		ConcurrencyTests: make(map[string]ConcurrencyResult),
	}

	fmt.Println("\n=== LMS BACKEND PERFORMANCE TEST ===")
	fmt.Printf("Base URL: %s\n", baseURL)

	// Baseline tests
	fmt.Println("\n--- 1. BASELINE TESTS (Single Request) ---")

	fmt.Print("Testing health endpoint...")
	duration, _ := measureRequest(baseURL + "/health")
	result.BaselineTests["Health"] = duration
	fmt.Printf(" %dms\n", duration)

	fmt.Print("Testing course list...")
	duration, _ = measureRequest(baseURL + "/api/v1/courses")
	result.BaselineTests["ListCourses"] = duration
	fmt.Printf(" %dms\n", duration)

	// Concurrency tests
	fmt.Println("\n--- 2. CONCURRENCY TESTS ---")

	levels := []int{10, 50, 100}
	for _, level := range levels {
		fmt.Printf("Testing %d concurrent users...", level)
		concResult := concurrentRequests(baseURL+"/api/v1/courses", level)
		result.ConcurrencyTests[fmt.Sprintf("Level_%d", level)] = concResult
		fmt.Printf(" Done\n")
		fmt.Printf("  Success: %d/%d | RPS: %.2f | Avg: %.2fms\n",
			concResult.SuccessfulRequests, concResult.TotalRequests,
			concResult.RequestsPerSecond, concResult.AvgResponseTime)
	}

	// Cache effectiveness test
	fmt.Println("\n--- 3. CACHE EFFECTIVENESS TEST ---")
	fmt.Print("Testing cache miss (first request)...")
	cacheMiss, _ := measureRequest(baseURL + "/api/v1/courses/1")
	fmt.Printf(" %dms\n", cacheMiss)

	fmt.Print("Testing cache hits (10 requests)...")
	totalHitTime := 0
	for i := 0; i < 10; i++ {
		hitTime, _ := measureRequest(baseURL + "/api/v1/courses/1")
		totalHitTime += hitTime
	}
	avgHitTime := float64(totalHitTime) / 10.0
	improvement := 0.0
	if cacheMiss > 0 {
		improvement = ((float64(cacheMiss) - avgHitTime) / float64(cacheMiss)) * 100
	}
	fmt.Printf(" Avg: %.2fms\n", avgHitTime)
	fmt.Printf("  Cache improvement: %.2f%%\n", improvement)

	result.CacheEffectiveness = CacheResult{
		CacheMissTime:      cacheMiss,
		CacheHitAvgTime:    avgHitTime,
		ImprovementPercent: improvement,
	}

	// Save results
	jsonDir := filepath.Join("tests", "scripts", "json", "performance")
	os.MkdirAll(jsonDir, 0755)
	filename := filepath.Join(jsonDir, fmt.Sprintf("performance_test_%s.json", time.Now().Format("20060102_150405")))
	data, _ := json.MarshalIndent(result, "", "  ")
	os.WriteFile(filename, data, 0644)

	fmt.Println("\n--- PERFORMANCE TEST SUMMARY ---")
	fmt.Println("\nBaseline Response Times:")
	for name, duration := range result.BaselineTests {
		fmt.Printf("  %s: %dms\n", name, duration)
	}

	fmt.Println("\nConcurrency Test Results:")
	for name, res := range result.ConcurrencyTests {
		fmt.Printf("  %s:\n", name)
		fmt.Printf("    Success Rate: %d/%d (%.2f%%)\n", res.SuccessfulRequests, res.TotalRequests,
			float64(res.SuccessfulRequests)/float64(res.TotalRequests)*100)
		fmt.Printf("    Requests/sec: %.2f\n", res.RequestsPerSecond)
		fmt.Printf("    Avg Response: %.2fms\n", res.AvgResponseTime)
	}

	fmt.Printf("\nResults saved to: %s\n", filename)
	fmt.Println("\n=== PERFORMANCE TEST COMPLETE ===")
}
