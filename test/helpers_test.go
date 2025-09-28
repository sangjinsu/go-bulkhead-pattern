package test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

// Response represents an HTTP response with timing information
type Response struct {
	StatusCode int
	Body       string
	Duration   time.Duration
	StartTime  time.Time
	EndTime    time.Time
	Error      error
}

// Statistics represents test results statistics
type Statistics struct {
	Total           int
	Success         int
	TooManyRequests int
	Errors          int
	AvgDuration     time.Duration
	MaxDuration     time.Duration
	MinDuration     time.Duration
}

// makeParallelRequests sends concurrent requests to the specified URL
func makeParallelRequests(url string, count int) []Response {
	var wg sync.WaitGroup
	responses := make([]Response, count)

	fmt.Printf("\n🚀 Starting %d parallel requests at %s\n", count, time.Now().Format("15:04:05.000000"))

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			start := time.Now()
			resp, err := http.Get(url)
			end := time.Now()
			duration := end.Sub(start)

			if err != nil {
				responses[index] = Response{
					Error:     err,
					Duration:  duration,
					StartTime: start,
					EndTime:   end,
				}
				fmt.Printf("  Request #%02d [ERROR]: %s → %s (%.3fms)\n",
					index+1, start.Format("15:04:05.000000"), end.Format("15:04:05.000000"),
					float64(duration.Nanoseconds())/1e6)
				return
			}
			defer resp.Body.Close()

			responses[index] = Response{
				StatusCode: resp.StatusCode,
				Duration:   duration,
				StartTime:  start,
				EndTime:    end,
			}

			statusIcon := "✅"
			if resp.StatusCode == 429 {
				statusIcon = "⚠️"
			}
			fmt.Printf("  Request #%02d [%s %d]: %s → %s (%.3fms)\n",
				index+1, statusIcon, resp.StatusCode,
				start.Format("15:04:05.000000"), end.Format("15:04:05.000000"),
				float64(duration.Nanoseconds())/1e6)
		}(i)
	}

	wg.Wait()
	fmt.Printf("✔️  All requests completed at %s\n", time.Now().Format("15:04:05.000000"))
	return responses
}

// analyzeResponses calculates statistics from responses
func analyzeResponses(responses []Response) Statistics {
	stats := Statistics{
		Total:       len(responses),
		MinDuration: time.Hour, // Initialize with large value
	}

	var totalDuration time.Duration

	for _, resp := range responses {
		if resp.Error != nil {
			stats.Errors++
			continue
		}

		switch resp.StatusCode {
		case http.StatusOK:
			stats.Success++
		case http.StatusTooManyRequests:
			stats.TooManyRequests++
		default:
			stats.Errors++
		}

		totalDuration += resp.Duration

		if resp.Duration > stats.MaxDuration {
			stats.MaxDuration = resp.Duration
		}
		if resp.Duration < stats.MinDuration {
			stats.MinDuration = resp.Duration
		}
	}

	if stats.Total > 0 {
		stats.AvgDuration = totalDuration / time.Duration(stats.Total)
	}

	return stats
}

// printResults displays test results in a formatted way
func printResults(stats Statistics) {
	fmt.Println("\n📊 Test Results")
	fmt.Println("==================================================")
	fmt.Printf("Total Requests:    %d\n", stats.Total)
	fmt.Printf("✅ Success (200):  %d (%.1f%%)\n",
		stats.Success, float64(stats.Success)*100/float64(stats.Total))
	fmt.Printf("⚠️  Rejected (429): %d (%.1f%%)\n",
		stats.TooManyRequests, float64(stats.TooManyRequests)*100/float64(stats.Total))
	fmt.Printf("❌ Errors:         %d (%.1f%%)\n",
		stats.Errors, float64(stats.Errors)*100/float64(stats.Total))
	fmt.Println("--------------------------------------------------")
	fmt.Printf("⏱️  Avg Duration:   %12.3fms (%.6fs)\n",
		float64(stats.AvgDuration.Nanoseconds())/1e6, stats.AvgDuration.Seconds())
	fmt.Printf("⏱️  Min Duration:   %12.3fms (%.6fs)\n",
		float64(stats.MinDuration.Nanoseconds())/1e6, stats.MinDuration.Seconds())
	fmt.Printf("⏱️  Max Duration:   %12.3fms (%.6fs)\n",
		float64(stats.MaxDuration.Nanoseconds())/1e6, stats.MaxDuration.Seconds())
	fmt.Println("==================================================")
}

// assertBulkheadBehavior verifies expected bulkhead behavior
func assertBulkheadBehavior(t *testing.T, stats Statistics, maxConcurrent int, totalRequests int) {
	t.Helper()

	// Verify that successful requests don't exceed max concurrent limit
	if stats.Success > maxConcurrent {
		t.Errorf("Expected max %d successful concurrent requests, got %d",
			maxConcurrent, stats.Success)
	}

	// Verify that excess requests were rejected with 429
	expectedRejected := totalRequests - maxConcurrent
	if expectedRejected > 0 && stats.TooManyRequests != expectedRejected {
		t.Errorf("Expected %d rejected requests (429), got %d",
			expectedRejected, stats.TooManyRequests)
	}

	// Log the results for debugging
	t.Logf("Bulkhead Test - Max Concurrent: %d, Total: %d, Success: %d, Rejected: %d",
		maxConcurrent, totalRequests, stats.Success, stats.TooManyRequests)
}

// waitForServerReady waits for the server to be ready
func waitForServerReady(url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("server not ready after %v", timeout)
}