package report

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/test-mars/mars-bench/internal/config"
	"github.com/test-mars/mars-bench/internal/metrics"
)

func TestWriteAndLoadJSON(t *testing.T) {
	summary := &metrics.Summary{
		StartTime:  time.Now().Add(-5 * time.Minute),
		EndTime:    time.Now(),
		DurationS:  300,
		TotalOps:   1000,
		OverallQPS: 3.33,
		Operations: map[string]*metrics.OpSummary{
			"point_read": {
				Count: 1000,
				QPS:   3.33,
				Latency: metrics.LatencyStats{
					MinMs: 0.5, MaxMs: 50.0, MeanMs: 5.0,
					P50Ms: 3.0, P95Ms: 10.0, P99Ms: 20.0, P999Ms: 40.0,
				},
				Errors: map[string]int64{},
			},
		},
		Timeline: []metrics.TimelinePoint{
			{ElapsedS: 5, QPS: 3.0, P50Ms: 3.1, P95Ms: 10.2},
		},
	}
	cfg := &config.Config{
		Connection: config.ConnectionConfig{URI: "mongodb://localhost", Database: "test"},
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "results.json")

	err := WriteJSON(path, summary, cfg)
	if err != nil {
		t.Fatalf("WriteJSON error: %v", err)
	}

	result, err := LoadResult(path)
	if err != nil {
		t.Fatalf("LoadResult error: %v", err)
	}
	if result.TotalOperations != 1000 {
		t.Errorf("TotalOperations = %d, want 1000", result.TotalOperations)
	}
	if result.OverallQPS != 3.33 {
		t.Errorf("OverallQPS = %f, want 3.33", result.OverallQPS)
	}
}
