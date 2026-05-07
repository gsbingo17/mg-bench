package report

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/test-mars/mars-bench/internal/config"
	"github.com/test-mars/mars-bench/internal/metrics"
)

type BenchmarkResult struct {
	Config          interface{}                   `json:"config"`
	StartTime       time.Time                     `json:"start_time"`
	EndTime         time.Time                     `json:"end_time"`
	DurationSeconds float64                       `json:"duration_seconds"`
	TotalOperations int64                         `json:"total_operations"`
	OverallQPS      float64                       `json:"overall_qps"`
	Operations      map[string]*metrics.OpSummary `json:"operations"`
	Timeline        []metrics.TimelinePoint       `json:"timeline"`
}

func WriteJSON(path string, summary *metrics.Summary, cfg *config.Config) error {
	result := &BenchmarkResult{
		Config:          cfg,
		StartTime:       summary.StartTime,
		EndTime:         summary.EndTime,
		DurationSeconds: summary.DurationS,
		TotalOperations: summary.TotalOps,
		OverallQPS:      summary.OverallQPS,
		Operations:      summary.Operations,
		Timeline:        summary.Timeline,
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling results: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing results file: %w", err)
	}

	return nil
}

func LoadResult(path string) (*BenchmarkResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading results file: %w", err)
	}

	var result BenchmarkResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parsing results file: %w", err)
	}

	return &result, nil
}
