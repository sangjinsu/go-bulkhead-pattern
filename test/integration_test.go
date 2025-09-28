package test

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestSlowAPIBulkhead tests the slow API bulkhead limit (3 concurrent requests)
func TestSlowAPIBulkhead(t *testing.T) {
	// Start server
	cmd := startTestServer(t)
	defer stopTestServer(cmd)

	// Wait for server to be ready
	if err := waitForServerReady("http://localhost:3000/health", 5*time.Second); err != nil {
		t.Fatalf("Server failed to start: %v", err)
	}

	// Test with 5 concurrent requests (3 should succeed, 2 should be rejected)
	responses := makeParallelRequests("http://localhost:3000/api/slow", 5)
	stats := analyzeResponses(responses)

	// Print results
	t.Log("Testing Slow API Bulkhead (max 3 concurrent)")
	printResults(stats)

	// Assertions
	if stats.Success > 3 {
		t.Errorf("Expected max 3 successful requests, got %d", stats.Success)
	}

	if stats.TooManyRequests < 2 {
		t.Errorf("Expected at least 2 rejected requests (429), got %d", stats.TooManyRequests)
	}

	// Verify slow API actually takes time
	if stats.Success > 0 && stats.MaxDuration < 4*time.Second {
		t.Errorf("Slow API should take ~5 seconds, but max duration was %v", stats.MaxDuration)
	}
}

// TestFastAPIBulkhead tests the fast API bulkhead limit (10 concurrent requests)
func TestFastAPIBulkhead(t *testing.T) {
	// Start server
	cmd := startTestServer(t)
	defer stopTestServer(cmd)

	// Wait for server to be ready
	if err := waitForServerReady("http://localhost:3000/health", 5*time.Second); err != nil {
		t.Fatalf("Server failed to start: %v", err)
	}

	// Test with 15 concurrent requests (10 should succeed, 5 should be rejected)
	responses := makeParallelRequests("http://localhost:3000/api/fast", 15)
	stats := analyzeResponses(responses)

	// Print results
	t.Log("Testing Fast API Bulkhead (max 10 concurrent)")
	printResults(stats)

	// Assertions
	if stats.Success > 10 {
		t.Errorf("Expected max 10 successful requests, got %d", stats.Success)
	}

	if stats.TooManyRequests < 5 {
		t.Errorf("Expected at least 5 rejected requests (429), got %d", stats.TooManyRequests)
	}

	// Fast API should be quick
	if stats.MaxDuration > 1*time.Second {
		t.Errorf("Fast API should be quick, but max duration was %v", stats.MaxDuration)
	}
}

// TestIsolationBetweenAPIs tests that slow API doesn't affect fast API
func TestIsolationBetweenAPIs(t *testing.T) {
	// Start server
	cmd := startTestServer(t)
	defer stopTestServer(cmd)

	// Wait for server to be ready
	if err := waitForServerReady("http://localhost:3000/health", 5*time.Second); err != nil {
		t.Fatalf("Server failed to start: %v", err)
	}

	t.Log("Testing isolation between Slow and Fast APIs")

	// First, saturate the slow API
	go func() {
		t.Log("Saturating Slow API...")
		responses := makeParallelRequests("http://localhost:3000/api/slow", 5)
		stats := analyzeResponses(responses)
		t.Logf("Slow API: Success=%d, Rejected=%d", stats.Success, stats.TooManyRequests)
	}()

	// Wait a bit to ensure slow API is processing
	time.Sleep(500 * time.Millisecond)

	// Now test fast API - should still work
	t.Log("Testing Fast API while Slow API is saturated...")
	responses := makeParallelRequests("http://localhost:3000/api/fast", 10)
	stats := analyzeResponses(responses)

	printResults(stats)

	// Fast API should still handle its full capacity
	if stats.Success < 10 {
		t.Errorf("Fast API should handle 10 requests even when Slow API is saturated, got %d",
			stats.Success)
	}

	t.Log("✅ Isolation verified: Fast API works independently of Slow API")
}

// TestRecoveryAfterLoad tests that the system recovers after load
func TestRecoveryAfterLoad(t *testing.T) {
	// Start server
	cmd := startTestServer(t)
	defer stopTestServer(cmd)

	// Wait for server to be ready
	if err := waitForServerReady("http://localhost:3000/health", 5*time.Second); err != nil {
		t.Fatalf("Server failed to start: %v", err)
	}

	t.Log("Testing recovery after load")

	// Phase 1: Apply load
	t.Log("Phase 1: Applying load...")
	responses1 := makeParallelRequests("http://localhost:3000/api/fast", 20)
	stats1 := analyzeResponses(responses1)
	t.Logf("Under load: Success=%d, Rejected=%d", stats1.Success, stats1.TooManyRequests)

	// Phase 2: Wait for recovery
	t.Log("Phase 2: Waiting for recovery...")
	time.Sleep(1 * time.Second)

	// Phase 3: Test after recovery
	t.Log("Phase 3: Testing after recovery...")
	responses2 := makeParallelRequests("http://localhost:3000/api/fast", 10)
	stats2 := analyzeResponses(responses2)

	printResults(stats2)

	// After recovery, should handle full capacity again
	if stats2.Success < 10 {
		t.Errorf("After recovery, should handle 10 requests, got %d", stats2.Success)
	}

	if stats2.TooManyRequests > 0 {
		t.Errorf("After recovery, should not reject any requests, but rejected %d",
			stats2.TooManyRequests)
	}

	t.Log("✅ Recovery verified: System returns to normal after load")
}

// Helper functions for managing test server

func startTestServer(t *testing.T) *exec.Cmd {
	t.Helper()

	// Build the application first
	buildCmd := exec.Command("go", "build", "-o", "test/test_server", "cmd/main.go")
	buildCmd.Dir = ".."
	if err := buildCmd.Run(); err != nil {
		t.Fatalf("Failed to build server: %v", err)
	}

	// Start the server
	cmd := exec.Command("./test_server")
	cmd.Dir = "../test"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	// Clean up binary on test completion
	t.Cleanup(func() {
		os.Remove("test_server")
	})

	return cmd
}

func stopTestServer(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		cmd.Process.Kill()
		cmd.Wait()
	}
}