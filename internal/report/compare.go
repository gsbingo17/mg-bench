package report

import (
	"fmt"
	"strings"
)

func FormatComparison(r1, r2 *BenchmarkResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n=== Comparison: run1 vs run2 ===\n\n")
	fmt.Fprintf(&b, "%-16s %-8s %12s %12s %10s\n", "Operation", "Metric", "Run1", "Run2", "Delta")
	fmt.Fprintf(&b, "%s\n", strings.Repeat("-", 62))

	allOps := map[string]bool{}
	for name := range r1.Operations {
		allOps[name] = true
	}
	for name := range r2.Operations {
		allOps[name] = true
	}

	for name := range allOps {
		op1, has1 := r1.Operations[name]
		op2, has2 := r2.Operations[name]
		if !has1 || !has2 {
			continue
		}

		writeRow(&b, name, "QPS", op1.QPS, op2.QPS)
		writeRow(&b, name, "p50", op1.Latency.P50Ms, op2.Latency.P50Ms)
		writeRow(&b, name, "p99", op1.Latency.P99Ms, op2.Latency.P99Ms)
	}

	return b.String()
}

func FormatSingle(r *BenchmarkResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n=== Benchmark Results ===\n\n")
	fmt.Fprintf(&b, "Duration: %.0fs | Total Ops: %d | Overall QPS: %.0f\n\n",
		r.DurationSeconds, r.TotalOperations, r.OverallQPS)

	fmt.Fprintf(&b, "%-16s %10s %8s %8s %8s %8s\n",
		"Operation", "Count", "QPS", "p50", "p95", "p99")
	fmt.Fprintf(&b, "%s\n", strings.Repeat("-", 66))

	for name, op := range r.Operations {
		fmt.Fprintf(&b, "%-16s %10d %8.0f %7.1fms %7.1fms %7.1fms\n",
			name, op.Count, op.QPS,
			op.Latency.P50Ms, op.Latency.P95Ms, op.Latency.P99Ms)
	}

	return b.String()
}

func writeRow(b *strings.Builder, op, metric string, v1, v2 float64) {
	var delta string
	if v1 != 0 {
		pct := (v2 - v1) / v1 * 100
		if pct >= 0 {
			delta = fmt.Sprintf("+%.1f%%", pct)
		} else {
			delta = fmt.Sprintf("%.1f%%", pct)
		}
	} else {
		delta = "N/A"
	}

	unit := ""
	if metric == "p50" || metric == "p95" || metric == "p99" {
		unit = "ms"
	}

	fmt.Fprintf(b, "%-16s %-8s %11.1f%s %11.1f%s %10s\n",
		op, metric, v1, unit, v2, unit, delta)
}
