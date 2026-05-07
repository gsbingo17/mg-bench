package metrics

import (
	"testing"
	"time"
)

func TestCollectorAggregation(t *testing.T) {
	c := NewCollector(false)
	c.Start()

	for i := 0; i < 100; i++ {
		c.Record(Result{
			Operation: "point_read",
			LatencyUs: int64((i + 1) * 1000),
			Err:       nil,
		})
	}
	for i := 0; i < 50; i++ {
		c.Record(Result{
			Operation: "query",
			LatencyUs: int64((i + 1) * 2000),
			Err:       nil,
		})
	}

	time.Sleep(50 * time.Millisecond)
	c.Stop()

	summary := c.Summary()
	if summary.TotalOps != 150 {
		t.Errorf("TotalOps = %d, want 150", summary.TotalOps)
	}

	pr, ok := summary.Operations["point_read"]
	if !ok {
		t.Fatal("missing point_read in summary")
	}
	if pr.Count != 100 {
		t.Errorf("point_read count = %d, want 100", pr.Count)
	}

	qr, ok := summary.Operations["query"]
	if !ok {
		t.Fatal("missing query in summary")
	}
	if qr.Count != 50 {
		t.Errorf("query count = %d, want 50", qr.Count)
	}
}
