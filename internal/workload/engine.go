package workload

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/time/rate"

	"github.com/test-mars/mars-bench/internal/config"
	"github.com/test-mars/mars-bench/internal/datagen"
	"github.com/test-mars/mars-bench/internal/metrics"
)

type Engine struct {
	coll        *mongo.Collection
	operations  []weightedOp
	totalWeight int
	concurrency int
	duration    time.Duration
	opCount     int
	rateLimiter *rate.Limiter
	warmup      time.Duration
	sampleSize  int
	sampler     *Sampler
	docGen      datagen.Generator
	collector   *metrics.Collector
	verbose     bool
	logQueries  bool
	opTimeout   time.Duration
}

type weightedOp struct {
	op     Operation
	weight int
}

func NewEngine(
	coll *mongo.Collection,
	benchCfg config.BenchConfig,
	docGen datagen.Generator,
	verbose bool,
	logQueries bool,
) (*Engine, error) {
	ops, totalWeight, err := buildOperations(benchCfg.Operations)
	if err != nil {
		return nil, err
	}

	var duration time.Duration
	if benchCfg.Duration != "" {
		duration, err = time.ParseDuration(benchCfg.Duration)
		if err != nil {
			return nil, fmt.Errorf("parsing duration: %w", err)
		}
	}

	var warmup time.Duration
	if benchCfg.Warmup != "" {
		warmup, err = time.ParseDuration(benchCfg.Warmup)
		if err != nil {
			return nil, fmt.Errorf("parsing warmup: %w", err)
		}
	}

	var limiter *rate.Limiter
	if benchCfg.RateLimit > 0 {
		limiter = rate.NewLimiter(rate.Limit(benchCfg.RateLimit), benchCfg.RateLimit)
	}

	var opTimeout time.Duration
	if benchCfg.OpTimeout != "" {
		opTimeout, err = time.ParseDuration(benchCfg.OpTimeout)
		if err != nil {
			return nil, fmt.Errorf("parsing op_timeout: %w", err)
		}
	}
	if opTimeout == 0 {
		opTimeout = 30 * time.Second
	}

	return &Engine{
		coll:        coll,
		operations:  ops,
		totalWeight: totalWeight,
		concurrency: benchCfg.Concurrency,
		duration:    duration,
		opCount:     benchCfg.OpCount,
		rateLimiter: limiter,
		warmup:      warmup,
		sampleSize:  benchCfg.SampleSize,
		sampler:     NewSampler(),
		docGen:      docGen,
		collector:   metrics.NewCollector(verbose),
		verbose:     verbose,
		logQueries:  logQueries,
		opTimeout:   opTimeout,
	}, nil
}

func (e *Engine) Run(ctx context.Context) (*metrics.Summary, error) {
	fmt.Printf("  Loading %d samples for query parameters...\n", e.sampleSize)
	sampleFields := e.extractSampleFields()
	if len(sampleFields) > 0 {
		if err := e.sampler.Load(ctx, e.coll, sampleFields, e.sampleSize); err != nil {
			return nil, fmt.Errorf("loading samples: %w", err)
		}
	}

	if e.warmup > 0 {
		fmt.Printf("  Warming up for %s...\n", e.warmup)
		warmCtx, warmCancel := context.WithTimeout(ctx, e.warmup)
		e.runWorkers(warmCtx, nil)
		warmCancel()
	}

	fmt.Println("  Running benchmark...")
	e.collector.Start()

	var benchCtx context.Context
	var benchCancel context.CancelFunc
	if e.duration > 0 {
		benchCtx, benchCancel = context.WithTimeout(ctx, e.duration)
	} else {
		benchCtx, benchCancel = context.WithCancel(ctx)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println("\n  Shutting down gracefully...")
		benchCancel()
	}()

	e.runWorkers(benchCtx, e.collector)
	benchCancel()
	e.collector.Stop()
	if e.verbose {
		fmt.Println()
	}

	return e.collector.Summary(), nil
}

func (e *Engine) runWorkers(ctx context.Context, collector *metrics.Collector) {
	var wg sync.WaitGroup
	for i := 0; i < e.concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				if e.rateLimiter != nil {
					if err := e.rateLimiter.Wait(ctx); err != nil {
						return
					}
				}

				op := e.pickOperation()
				opCtx, opCancel := context.WithTimeout(context.Background(), e.opTimeout)
				start := time.Now()
				err := op.Execute(opCtx, e.coll, e.sampler, e.docGen, e.logQueries)
				latencyUs := time.Since(start).Microseconds()
				opCancel()

				if ctx.Err() != nil {
					return
				}

				if collector != nil {
					collector.Record(metrics.Result{
						Operation: op.Name(),
						LatencyUs: latencyUs,
						Err:       err,
					})
				}
			}
		}()
	}
	wg.Wait()
}

func (e *Engine) pickOperation() Operation {
	r := rand.Intn(e.totalWeight)
	cumulative := 0
	for _, wo := range e.operations {
		cumulative += wo.weight
		if r < cumulative {
			return wo.op
		}
	}
	return e.operations[len(e.operations)-1].op
}

func (e *Engine) extractSampleFields() []string {
	seen := map[string]bool{}
	for _, wo := range e.operations {
		switch op := wo.op.(type) {
		case *PointRead:
			seen[op.KeyField] = true
		case *BatchRead:
			seen[op.KeyField] = true
		case *BatchDelete:
			seen[op.KeyField] = true
		case *Query:
			for field, src := range op.Filter {
				if src.Source == "sample" {
					seen[field] = true
				}
			}
		case *MultiQuery:
			seen[op.HashKey] = true
		}
	}
	fields := make([]string, 0, len(seen))
	for f := range seen {
		fields = append(fields, f)
	}
	return fields
}

func buildOperations(configs []config.OperationConfig) ([]weightedOp, int, error) {
	var ops []weightedOp
	var totalWeight int

	for _, oc := range configs {
		var op Operation
		switch oc.Type {
		case "point_read":
			pr := &PointRead{
				KeyField: getStringParam(oc.Params, "key_field", "_id"),
			}
			if pf, ok := oc.Params["projected_fields"]; ok {
				if arr, ok := pf.([]interface{}); ok {
					for _, v := range arr {
						if s, ok := v.(string); ok {
							pr.ProjectedFields = append(pr.ProjectedFields, s)
						}
					}
				}
			}
			op = pr

		case "single_write":
			op = &SingleWrite{Mode: getStringParam(oc.Params, "mode", "insert")}

		case "batch_read":
			op = &BatchRead{
				KeyField:  getStringParam(oc.Params, "key_field", "_id"),
				BatchSize: getIntParam(oc.Params, "batch_size", 25),
			}

		case "batch_write":
			op = &BatchWrite{}

		case "batch_delete":
			op = &BatchDelete{
				KeyField:  getStringParam(oc.Params, "key_field", "_id"),
				BatchSize: getIntParam(oc.Params, "batch_size", 25),
			}

		case "query":
			q := &Query{
				Limit: int64(getIntParam(oc.Params, "limit", 30)),
			}
			q.Filter = parseFilterParams(oc.Params)
			q.Sort = parseSortParams(oc.Params)
			op = q

		case "query_count":
			qc := &QueryCount{}
			qc.Filter = parseFilterParams(oc.Params)
			op = qc

		case "scan":
			op = &Scan{Limit: int64(getIntParam(oc.Params, "limit", 100))}

		case "scan_count":
			op = &ScanCount{}

		case "multi_query":
			op = &MultiQuery{
				HashKey:      getStringParam(oc.Params, "hash_key", ""),
				HashKeyCount: getIntParam(oc.Params, "hash_key_count", 10),
				Concurrency:  getIntParam(oc.Params, "concurrency", 10),
				Limit:        int64(getIntParam(oc.Params, "limit", 30)),
			}

		case "parallel_scan":
			op = &ParallelScan{
				Segments: getIntParam(oc.Params, "segments", 4),
				Limit:    int64(getIntParam(oc.Params, "limit", 100)),
			}

		default:
			return nil, 0, fmt.Errorf("unknown operation type: %q", oc.Type)
		}

		ops = append(ops, weightedOp{op: op, weight: oc.Weight})
		totalWeight += oc.Weight
	}

	return ops, totalWeight, nil
}

func parseFilterParams(params map[string]interface{}) map[string]ParamSource {
	filter := make(map[string]ParamSource)
	raw, ok := params["filter"]
	if !ok {
		return filter
	}
	filterMap, ok := raw.(map[string]interface{})
	if !ok {
		return filter
	}
	for field, val := range filterMap {
		switch v := val.(type) {
		case map[string]interface{}:
			ps := ParamSource{
				Source: getStringParam(v, "source", "sample"),
			}
			if vals, ok := v["values"]; ok {
				if arr, ok := vals.([]interface{}); ok {
					for _, item := range arr {
						if s, ok := item.(string); ok {
							ps.Values = append(ps.Values, s)
						}
					}
				}
			}
			filter[field] = ps
		}
	}
	return filter
}

func parseSortParams(params map[string]interface{}) bson.D {
	raw, ok := params["sort"]
	if !ok {
		return nil
	}
	sortMap, ok := raw.(map[string]interface{})
	if !ok {
		return nil
	}
	var sort bson.D
	for field, dir := range sortMap {
		d := 1
		switch v := dir.(type) {
		case int:
			d = v
		case float64:
			d = int(v)
		}
		sort = append(sort, bson.E{Key: field, Value: d})
	}
	return sort
}

func getStringParam(params map[string]interface{}, key, defaultVal string) string {
	if v, ok := params[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return defaultVal
}

func getIntParam(params map[string]interface{}, key string, defaultVal int) int {
	if v, ok := params[key]; ok {
		switch n := v.(type) {
		case int:
			return n
		case float64:
			return int(n)
		}
	}
	return defaultVal
}
