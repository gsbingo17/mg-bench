package metrics

import (
	hdrhistogram "github.com/HdrHistogram/hdrhistogram-go"
)

type Histogram struct {
	hist *hdrhistogram.Histogram
}

func NewHistogram() *Histogram {
	return &Histogram{
		hist: hdrhistogram.New(1, 3600000000, 3),
	}
}

func (h *Histogram) Record(valueUs int64) {
	h.hist.RecordValue(valueUs)
}

func (h *Histogram) Percentile(p float64) int64 {
	return h.hist.ValueAtQuantile(p)
}

func (h *Histogram) Count() int64 {
	return h.hist.TotalCount()
}

func (h *Histogram) Min() int64 {
	return h.hist.Min()
}

func (h *Histogram) Max() int64 {
	return h.hist.Max()
}

func (h *Histogram) Mean() float64 {
	return h.hist.Mean()
}

func (h *Histogram) Reset() {
	h.hist.Reset()
}
