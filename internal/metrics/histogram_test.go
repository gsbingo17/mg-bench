package metrics

import "testing"

func TestHistogramRecordAndPercentiles(t *testing.T) {
	h := NewHistogram()
	for i := 1; i <= 100; i++ {
		h.Record(int64(i))
	}
	if h.Count() != 100 {
		t.Errorf("Count = %d, want 100", h.Count())
	}
	p50 := h.Percentile(50)
	if p50 < 45 || p50 > 55 {
		t.Errorf("p50 = %d, want ~50", p50)
	}
	p99 := h.Percentile(99)
	if p99 < 95 || p99 > 100 {
		t.Errorf("p99 = %d, want ~99", p99)
	}
	if h.Min() != 1 {
		t.Errorf("Min = %d, want 1", h.Min())
	}
	if h.Max() != 100 {
		t.Errorf("Max = %d, want 100", h.Max())
	}
}
