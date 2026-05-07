package metrics

import (
	"fmt"
	"strings"
	"time"
)

func FormatLive(elapsed time.Duration, totalOps int64, qps float64, p50, p95, p99 float64, errors int64) string {
	return fmt.Sprintf("\r[%s] QPS: %.0f | p50: %.1fms | p95: %.1fms | p99: %.1fms | errors: %d",
		formatDuration(elapsed), qps, p50, p95, p99, errors)
}

func FormatFinal(s *Summary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n=== Benchmark Results ===\n")
	fmt.Fprintf(&b, "Duration: %s | Total Ops: %s | Overall QPS: %.0f\n\n",
		formatDuration(time.Duration(s.DurationS*float64(time.Second))),
		formatCount(s.TotalOps),
		s.OverallQPS)

	fmt.Fprintf(&b, "%-16s %10s %8s %8s %8s %8s %8s\n",
		"Operation", "Count", "QPS", "p50", "p95", "p99", "Errors")
	fmt.Fprintf(&b, "%s\n", strings.Repeat("-", 76))

	for name, op := range s.Operations {
		var errCount int64
		for _, c := range op.Errors {
			errCount += c
		}
		fmt.Fprintf(&b, "%-16s %10s %8.0f %7.1fms %7.1fms %7.1fms %8d\n",
			name,
			formatCount(op.Count),
			op.QPS,
			op.Latency.P50Ms,
			op.Latency.P95Ms,
			op.Latency.P99Ms,
			errCount)
	}

	return b.String()
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	m := d / time.Minute
	s := (d % time.Minute) / time.Second
	return fmt.Sprintf("%02d:%02d", m, s)
}

func formatCount(n int64) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}
	s := fmt.Sprintf("%d", n)
	var result []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(c))
	}
	return string(result)
}
