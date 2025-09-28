package test

import (
	"testing"
	"time"
)

// TestSimpleBulkhead runs a simple test of the bulkhead pattern
func TestSimpleBulkhead(t *testing.T) {
	// Start server
	cmd := startTestServer(t)
	defer stopTestServer(cmd)

	// Wait for server to be ready
	if err := waitForServerReady("http://localhost:3000/health", 5*time.Second); err != nil {
		t.Fatalf("Server failed to start: %v", err)
	}

	t.Run("FastAPI_Bulkhead", func(t *testing.T) {
		// Test fast API with 15 concurrent requests
		responses := makeParallelRequests("http://localhost:3000/api/fast", 15)
		stats := analyzeResponses(responses)

		t.Log("Fast API Test (max 10 concurrent):")
		t.Logf("  Success: %d", stats.Success)
		t.Logf("  Rejected: %d", stats.TooManyRequests)
		t.Logf("  Errors: %d", stats.Errors)

		// Verify bulkhead behavior
		assertBulkheadBehavior(t, stats, 10, 15)
	})

	t.Run("SlowAPI_Bulkhead", func(t *testing.T) {
		// Test slow API with 5 concurrent requests
		responses := makeParallelRequests("http://localhost:3000/api/slow", 5)
		stats := analyzeResponses(responses)

		t.Log("Slow API Test (max 3 concurrent):")
		t.Logf("  Success: %d", stats.Success)
		t.Logf("  Rejected: %d", stats.TooManyRequests)
		t.Logf("  Errors: %d", stats.Errors)
		t.Logf("  Max Duration: %v", stats.MaxDuration)

		// Verify bulkhead behavior
		assertBulkheadBehavior(t, stats, 3, 5)

		// Verify slow API actually takes time
		if stats.Success > 0 && stats.MaxDuration < 4*time.Second {
			t.Errorf("Slow API should take ~5 seconds, but max duration was %v", stats.MaxDuration)
		}
	})

	t.Run("Isolation_Test", func(t *testing.T) {
		// Start slow requests in background
		done := make(chan bool)
		go func() {
			slowResponses := makeParallelRequests("http://localhost:3000/api/slow", 5)
			slowStats := analyzeResponses(slowResponses)
			t.Logf("Background slow API: Success=%d, Rejected=%d",
				slowStats.Success, slowStats.TooManyRequests)
			done <- true
		}()

		// Wait a bit for slow requests to start
		time.Sleep(500 * time.Millisecond)

		// Fast API should still work
		fastResponses := makeParallelRequests("http://localhost:3000/api/fast", 5)
		fastStats := analyzeResponses(fastResponses)

		t.Log("Fast API while Slow API is saturated:")
		t.Logf("  Success: %d", fastStats.Success)
		t.Logf("  Rejected: %d", fastStats.TooManyRequests)

		if fastStats.Success != 5 {
			t.Errorf("Fast API should handle all 5 requests even when Slow API is saturated, got %d",
				fastStats.Success)
		}

		// Wait for slow requests to complete
		<-done
		t.Log("✅ Isolation verified")
	})
}