package test

import (
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestConcurrentLoad tests system behavior under heavy concurrent load
func TestConcurrentLoad(t *testing.T) {
	// Start server
	cmd := startTestServer(t)
	defer stopTestServer(cmd)

	// Wait for server to be ready
	if err := waitForServerReady("http://localhost:3000/health", 5*time.Second); err != nil {
		t.Fatalf("Server failed to start: %v", err)
	}

	t.Log("Testing system under heavy concurrent load (100 requests)")

	var success, rejected, errors int32
	var wg sync.WaitGroup

	// Send 100 concurrent requests to fast API
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			start := time.Now()
			responses := makeParallelRequests("http://localhost:3000/api/fast", 1)
			duration := time.Since(start)

			if len(responses) > 0 {
				switch responses[0].StatusCode {
				case 200:
					atomic.AddInt32(&success, 1)
				case 429:
					atomic.AddInt32(&rejected, 1)
				default:
					atomic.AddInt32(&errors, 1)
				}
			}

			if id%10 == 0 {
				t.Logf("Request batch %d completed in %v", id, duration)
			}
		}(i)

		// Small delay to spread requests
		if i%10 == 0 {
			time.Sleep(10 * time.Millisecond)
		}
	}

	wg.Wait()

	t.Log("\n📊 Load Test Results")
	t.Log("==================================================")
	t.Logf("Total Requests:    100")
	t.Logf("✅ Success (200):  %d", success)
	t.Logf("⚠️  Rejected (429): %d", rejected)
	t.Logf("❌ Errors:         %d", errors)
	t.Log("==================================================")

	// Verify bulkhead is working
	if success == 0 {
		t.Error("No requests succeeded under load")
	}

	if rejected == 0 {
		t.Error("Expected some requests to be rejected under heavy load")
	}

	// Success + Rejected should equal total (minus errors)
	total := success + rejected + errors
	if total != 100 {
		t.Errorf("Request count mismatch: success=%d, rejected=%d, errors=%d, total=%d",
			success, rejected, errors, total)
	}
}

// TestSustainedLoad tests system behavior under sustained load over time
func TestSustainedLoad(t *testing.T) {
	// Start server
	cmd := startTestServer(t)
	defer stopTestServer(cmd)

	// Wait for server to be ready
	if err := waitForServerReady("http://localhost:3000/health", 5*time.Second); err != nil {
		t.Fatalf("Server failed to start: %v", err)
	}

	t.Log("Testing sustained load over 10 seconds")

	duration := 10 * time.Second
	deadline := time.Now().Add(duration)

	var totalRequests, successCount, rejectedCount int32
	var wg sync.WaitGroup

	// Start continuous load
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for time.Now().Before(deadline) {
				atomic.AddInt32(&totalRequests, 1)

				responses := makeParallelRequests("http://localhost:3000/api/fast", 1)
				if len(responses) > 0 {
					switch responses[0].StatusCode {
					case 200:
						atomic.AddInt32(&successCount, 1)
					case 429:
						atomic.AddInt32(&rejectedCount, 1)
					}
				}

				// Small delay between requests
				time.Sleep(50 * time.Millisecond)
			}

			t.Logf("Worker %d completed", workerID)
		}(i)
	}

	wg.Wait()

	throughput := float64(successCount) / duration.Seconds()
	rejectionRate := float64(rejectedCount) * 100 / float64(totalRequests)

	t.Log("\n📊 Sustained Load Test Results")
	t.Log("==================================================")
	t.Logf("Test Duration:     %v", duration)
	t.Logf("Total Requests:    %d", totalRequests)
	t.Logf("✅ Success:        %d", successCount)
	t.Logf("⚠️  Rejected:       %d", rejectedCount)
	t.Logf("📈 Throughput:     %.2f req/s", throughput)
	t.Logf("📉 Rejection Rate: %.2f%%", rejectionRate)
	t.Log("==================================================")

	// Verify system stability
	if successCount == 0 {
		t.Error("No requests succeeded during sustained load")
	}

	if throughput < 1.0 {
		t.Errorf("Throughput too low: %.2f req/s", throughput)
	}
}

// BenchmarkBulkheadThroughput benchmarks the throughput with bulkhead
func BenchmarkBulkheadThroughput(b *testing.B) {
	// Start server
	cmd := exec.Command("go", "run", "./cmd/main.go")
	if err := cmd.Start(); err != nil {
		b.Fatalf("Failed to start server: %v", err)
	}
	defer func() {
		cmd.Process.Kill()
		cmd.Wait()
	}()

	// Wait for server
	time.Sleep(2 * time.Second)

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			responses := makeParallelRequests("http://localhost:3000/api/fast", 1)
			if len(responses) == 0 || responses[0].Error != nil {
				b.Errorf("Request failed")
			}
		}
	})

	b.StopTimer()

	b.Logf("Benchmark completed: %d operations", b.N)
}

// TestBulkheadPerformanceComparison compares performance with different bulkhead sizes
func TestBulkheadPerformanceComparison(t *testing.T) {
	// Skip in short mode
	if testing.Short() {
		t.Skip("Skipping performance comparison in short mode")
	}

	// Start server
	cmd := startTestServer(t)
	defer stopTestServer(cmd)

	// Wait for server to be ready
	if err := waitForServerReady("http://localhost:3000/health", 5*time.Second); err != nil {
		t.Fatalf("Server failed to start: %v", err)
	}

	t.Log("Comparing performance of different endpoints")

	// Test configurations
	tests := []struct {
		name     string
		endpoint string
		requests int
	}{
		{"Fast API (10 limit)", "http://localhost:3000/api/fast", 50},
		{"Slow API (3 limit)", "http://localhost:3000/api/slow", 10},
		{"Health Check (no limit)", "http://localhost:3000/health", 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			responses := makeParallelRequests(tt.endpoint, tt.requests)
			duration := time.Since(start)

			stats := analyzeResponses(responses)

			t.Logf("%s Results:", tt.name)
			t.Logf("  Duration: %v", duration)
			t.Logf("  Success: %d/%d", stats.Success, tt.requests)
			t.Logf("  Rejected: %d", stats.TooManyRequests)
			t.Logf("  Avg Response Time: %v", stats.AvgDuration)

			if tt.endpoint == "http://localhost:3000/health" && stats.TooManyRequests > 0 {
				t.Error("Health check should never be rate limited")
			}
		})
	}
}