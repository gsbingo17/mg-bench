package report

import (
	"strings"
	"testing"

	"github.com/test-mars/mars-bench/internal/metrics"
)

func TestFormatComparison(t *testing.T) {
	r1 := &BenchmarkResult{
		TotalOperations: 1000,
		OverallQPS:      100,
		Operations: map[string]*metrics.OpSummary{
			"point_read": {
				Count: 1000, QPS: 100,
				Latency: metrics.LatencyStats{P50Ms: 2.0, P99Ms: 10.0},
				Errors:  map[string]int64{},
			},
		},
	}
	r2 := &BenchmarkResult{
		TotalOperations: 1200,
		OverallQPS:      120,
		Operations: map[string]*metrics.OpSummary{
			"point_read": {
				Count: 1200, QPS: 120,
				Latency: metrics.LatencyStats{P50Ms: 1.8, P99Ms: 9.0},
				Errors:  map[string]int64{},
			},
		},
	}

	output := FormatComparison(r1, r2)
	if !strings.Contains(output, "point_read") {
		t.Error("comparison output should contain 'point_read'")
	}
	if !strings.Contains(output, "+20.0%") {
		t.Errorf("comparison output should contain '+20.0%%' QPS delta, got:\n%s", output)
	}
}
