package metrics

import (
	"fmt"
	"sync"
	"time"
)

type Result struct {
	Operation string
	LatencyUs int64
	Err       error
}

type OpMetrics struct {
	Count   int64
	Errors  map[string]int64
	Latency *Histogram
}

type TimelinePoint struct {
	ElapsedS float64 `json:"elapsed_s"`
	QPS      float64 `json:"qps"`
	P50Ms    float64 `json:"p50_ms"`
	P95Ms    float64 `json:"p95_ms"`
}

type Summary struct {
	StartTime  time.Time
	EndTime    time.Time
	DurationS  float64
	TotalOps   int64
	OverallQPS float64
	Operations map[string]*OpSummary
	Timeline   []TimelinePoint
}

type OpSummary struct {
	Count   int64
	QPS     float64
	Latency LatencyStats
	Errors  map[string]int64
}

type LatencyStats struct {
	MinMs  float64 `json:"min"`
	MaxMs  float64 `json:"max"`
	MeanMs float64 `json:"mean"`
	P50Ms  float64 `json:"p50"`
	P95Ms  float64 `json:"p95"`
	P99Ms  float64 `json:"p99"`
	P999Ms float64 `json:"p999"`
}

type Collector struct {
	results   chan Result
	ops       map[string]*OpMetrics
	mu        sync.RWMutex
	startTime time.Time
	timeline  []TimelinePoint
	done      chan struct{}
	stopped   bool
	verbose   bool

	lastSnapCount int64
	lastSnapTime  time.Time
}

func NewCollector(verbose bool) *Collector {
	return &Collector{
		results: make(chan Result, 10000),
		ops:     make(map[string]*OpMetrics),
		done:    make(chan struct{}),
		verbose: verbose,
	}
}

func (c *Collector) Start() {
	c.startTime = time.Now()
	c.lastSnapTime = c.startTime
	go c.collect()
}

func (c *Collector) Record(r Result) {
	if !c.stopped {
		c.results <- r
	}
}

func (c *Collector) Stop() {
	c.stopped = true
	close(c.results)
	<-c.done
}

func (c *Collector) collect() {
	defer close(c.done)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case r, ok := <-c.results:
			if !ok {
				return
			}
			c.mu.Lock()
			om, exists := c.ops[r.Operation]
			if !exists {
				om = &OpMetrics{
					Latency: NewHistogram(),
					Errors:  make(map[string]int64),
				}
				c.ops[r.Operation] = om
			}
			om.Count++
			om.Latency.Record(r.LatencyUs)
			if r.Err != nil {
				om.Errors[r.Err.Error()]++
			}
			c.mu.Unlock()

		case <-ticker.C:
			c.snapshot()
		}
	}
}

func (c *Collector) snapshot() {
	c.mu.RLock()
	defer c.mu.RUnlock()

	elapsed := time.Since(c.startTime)
	var totalCount int64
	var totalErrors int64
	var totalP50, totalP95, totalP99 float64
	opCount := 0

	for _, om := range c.ops {
		totalCount += om.Count
		totalP50 += float64(om.Latency.Percentile(50)) / 1000.0
		totalP95 += float64(om.Latency.Percentile(95)) / 1000.0
		totalP99 += float64(om.Latency.Percentile(99)) / 1000.0
		for _, ec := range om.Errors {
			totalErrors += ec
		}
		opCount++
	}

	dt := time.Since(c.lastSnapTime).Seconds()
	snapQPS := float64(totalCount-c.lastSnapCount) / dt

	if opCount > 0 {
		c.timeline = append(c.timeline, TimelinePoint{
			ElapsedS: elapsed.Seconds(),
			QPS:      snapQPS,
			P50Ms:    totalP50 / float64(opCount),
			P95Ms:    totalP95 / float64(opCount),
		})

		if c.verbose {
			fmt.Print(FormatLive(elapsed, totalCount, snapQPS,
				totalP50/float64(opCount),
				totalP95/float64(opCount),
				totalP99/float64(opCount),
				totalErrors))
		}
	}

	c.lastSnapCount = totalCount
	c.lastSnapTime = time.Now()
}

func (c *Collector) Summary() *Summary {
	c.mu.RLock()
	defer c.mu.RUnlock()

	endTime := time.Now()
	durationS := endTime.Sub(c.startTime).Seconds()

	var totalOps int64
	opSummaries := make(map[string]*OpSummary)

	for name, om := range c.ops {
		totalOps += om.Count
		opSummaries[name] = &OpSummary{
			Count: om.Count,
			QPS:   float64(om.Count) / durationS,
			Latency: LatencyStats{
				MinMs:  float64(om.Latency.Min()) / 1000.0,
				MaxMs:  float64(om.Latency.Max()) / 1000.0,
				MeanMs: om.Latency.Mean() / 1000.0,
				P50Ms:  float64(om.Latency.Percentile(50)) / 1000.0,
				P95Ms:  float64(om.Latency.Percentile(95)) / 1000.0,
				P99Ms:  float64(om.Latency.Percentile(99)) / 1000.0,
				P999Ms: float64(om.Latency.Percentile(99.9)) / 1000.0,
			},
			Errors: om.Errors,
		}
	}

	return &Summary{
		StartTime:  c.startTime,
		EndTime:    endTime,
		DurationS:  durationS,
		TotalOps:   totalOps,
		OverallQPS: float64(totalOps) / durationS,
		Operations: opSummaries,
		Timeline:   c.timeline,
	}
}
