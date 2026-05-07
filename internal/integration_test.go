//go:build integration

package internal

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/test-mars/mars-bench/internal/config"
	"github.com/test-mars/mars-bench/internal/datagen"
	"github.com/test-mars/mars-bench/internal/driver"
	"github.com/test-mars/mars-bench/internal/report"
	"github.com/test-mars/mars-bench/internal/workload"
)

func TestIntegrationGenerateAndBench(t *testing.T) {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}

	ctx := context.Background()
	client, err := driver.Connect(ctx, config.ConnectionConfig{URI: uri, Database: "mars_bench_test"})
	if err != nil {
		t.Skipf("skipping integration test: %v", err)
	}
	defer client.Disconnect(ctx)

	coll := client.Collection("integration_test")
	coll.Drop(ctx)

	gen := datagen.NewOrderGenerator(nil)
	docs := gen.GenerateBatch(100)
	_, err = coll.InsertMany(ctx, docs)
	if err != nil {
		t.Fatalf("InsertMany error: %v", err)
	}

	benchCfg := config.BenchConfig{
		Collection:  "integration_test",
		Concurrency: 2,
		Duration:    "5s",
		SampleSize:  50,
		Operations: []config.OperationConfig{
			{Type: "point_read", Weight: 50, Params: map[string]interface{}{"key_field": "order_id"}},
			{Type: "scan", Weight: 50, Params: map[string]interface{}{"limit": float64(10)}},
		},
	}

	engine, err := workload.NewEngine(coll, benchCfg, gen, false, false)
	if err != nil {
		t.Fatalf("NewEngine error: %v", err)
	}

	summary, err := engine.Run(ctx)
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}

	if summary.TotalOps == 0 {
		t.Error("expected TotalOps > 0")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "results.json")
	cfg := &config.Config{Connection: config.ConnectionConfig{URI: uri, Database: "mars_bench_test"}}
	if err := report.WriteJSON(path, summary, cfg); err != nil {
		t.Fatalf("WriteJSON error: %v", err)
	}

	result, err := report.LoadResult(path)
	if err != nil {
		t.Fatalf("LoadResult error: %v", err)
	}
	if result.TotalOperations == 0 {
		t.Error("loaded result has 0 operations")
	}

	coll.Drop(ctx)
}
