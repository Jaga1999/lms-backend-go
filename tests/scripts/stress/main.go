package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

const baseURL = "http://localhost:8080"

type StressResult struct {
	Timestamp      string                    `json:"timestamp"`
	Tests          map[string]LoadTestResult `json:"tests"`
	BreakingPoint  string                    `json:"breaking_point"`
	RecoveryStatus string                    `json:"recovery_status"`
}

type LoadTestResult struct {
	Users         int     `json:"users"`
	Duration      float64 `json:"duration_seconds"`
	TotalRequests int64   `json:"total_requests"`
	Successes     int64   `json:"successes"`
	Failures      int64   `json:"failures"`
	SuccessRate   float64 `json:"success_rate_percent"`
	Throughput    float64 `json:"throughput_req_per_sec"`
}

func runLoadTest(users int, durationSec int, testName string) LoadTestResult {
	fmt.Printf("\nTest: %s\n", testName)
	fmt.Printf("Users: %d | Duration: %ds\n", users, durationSec)

	var wg sync.WaitGroup
	var totalReqs, successes, failures int64

	start := time.Now()
	endTime := start.Add(time.Duration(durationSec) * time.Second)

	for i := 0; i < users; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client := &http.Client{Timeout: 5 * time.Second}

			for time.Now().Before(endTime) {
				resp, err := client.Get(baseURL + "/api/v1/courses")
				atomic.AddInt64(&totalReqs, 1)

				if err == nil && resp.StatusCode == 200 {
					atomic.AddInt64(&successes, 1)
					resp.Body.Close()
				} else {
					atomic.AddInt64(&failures, 1)
					if resp != nil {
						resp.Body.Close()
					}
				}

				time.Sleep(100 * time.Millisecond)
			}
		}()
	}

	wg.Wait()
	duration := time.Since(start).Seconds()

	successRate := 0.0
	if totalReqs > 0 {
		successRate = (float64(successes) / float64(totalReqs)) * 100
	}

	throughput := 0.0
	if duration > 0 {
		throughput = float64(totalReqs) / duration
	}

	result := LoadTestResult{
		Users:         users,
		Duration:      duration,
		TotalRequests: totalReqs,
		Successes:     successes,
		Failures:      failures,
		SuccessRate:   successRate,
		Throughput:    throughput,
	}

	fmt.Println("  Results:")
	fmt.Printf("    Total Requests: %d\n", totalReqs)
	fmt.Printf("    Success Rate: %.2f%%\n", successRate)
	fmt.Printf("    Throughput: %.2f req/s\n", throughput)

	return result
}

func main() {
	stressResult := StressResult{
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
		Tests:     make(map[string]LoadTestResult),
	}

	fmt.Println("\n=== LMS BACKEND STRESS TEST ===")
	fmt.Printf("Base URL: %s\n", baseURL)

	// Gradual load increase
	fmt.Println("\n--- 1. GRADUAL LOAD INCREASE ---")
	rampLevels := []int{1, 10, 25, 50, 75, 100}

	for _, level := range rampLevels {
		result := runLoadTest(level, 10, fmt.Sprintf("Ramp_%d", level))
		stressResult.Tests[fmt.Sprintf("Ramp_%d", level)] = result

		if result.SuccessRate < 90 {
			fmt.Println("  WARNING: Success rate dropped below 90%!")
		}
	}

	// Sustained load
	fmt.Println("\n--- 2. SUSTAINED LOAD TEST ---")
	sustained := runLoadTest(100, 60, "Sustained_100_Users")
	stressResult.Tests["Sustained_100_Users"] = sustained

	// Spike test
	fmt.Println("\n--- 3. SPIKE TEST ---")
	spike := runLoadTest(200, 30, "Spike_200_Users")
	stressResult.Tests["Spike_200_Users"] = spike

	// Breaking point
	fmt.Println("\n--- 4. BREAKING POINT TEST ---")
	breakingPoint := "Not found (system handled 500+ users)"
	testLevels := []int{100, 200, 300, 400, 500}

	for _, level := range testLevels {
		result := runLoadTest(level, 15, fmt.Sprintf("Breaking_Point_%d", level))
		stressResult.Tests[fmt.Sprintf("Breaking_Point_%d", level)] = result

		if result.SuccessRate < 50 {
			breakingPoint = fmt.Sprintf("%d users", level)
			fmt.Printf("  BREAKING POINT FOUND: %d users\n", level)
			break
		}
	}
	stressResult.BreakingPoint = breakingPoint

	// Recovery test
	fmt.Println("\n--- 5. RECOVERY TEST ---")
	fmt.Println("Applying heavy load (300 users for 20s)...")
	overload := runLoadTest(300, 20, "Recovery_Overload")
	stressResult.Tests["Recovery_Overload"] = overload

	fmt.Println("\nCooldown period (10s)...")
	time.Sleep(10 * time.Second)

	fmt.Println("\nTesting recovery (50 users for 15s)...")
	recovery := runLoadTest(50, 15, "Recovery_Normal")
	stressResult.Tests["Recovery_Normal"] = recovery

	if recovery.SuccessRate > 95 {
		fmt.Println("  System recovered successfully!")
		stressResult.RecoveryStatus = "Success"
	} else {
		fmt.Println("  WARNING: System did not fully recover!")
		stressResult.RecoveryStatus = "Degraded"
	}

	// Save results
	jsonDir := filepath.Join("tests", "scripts", "json", "stress")
	os.MkdirAll(jsonDir, 0755)
	filename := filepath.Join(jsonDir, fmt.Sprintf("stress_test_%s.json", time.Now().Format("20060102_150405")))
	data, _ := json.MarshalIndent(stressResult, "", "  ")
	os.WriteFile(filename, data, 0644)

	fmt.Println("\n--- STRESS TEST SUMMARY ---")
	fmt.Printf("\nBreaking Point: %s\n", stressResult.BreakingPoint)
	fmt.Printf("Recovery Status: %s\n", stressResult.RecoveryStatus)
	fmt.Printf("\nResults saved to: %s\n", filename)
	fmt.Println("\n=== STRESS TEST COMPLETE ===")
}
