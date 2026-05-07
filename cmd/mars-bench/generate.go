package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/cobra"
	"github.com/test-mars/mars-bench/internal/config"
	"github.com/test-mars/mars-bench/internal/datagen"
	"github.com/test-mars/mars-bench/internal/driver"
	"github.com/test-mars/mars-bench/internal/workload"
)

func buildGenerator(cfg *config.Config) (datagen.Generator, error) {
	schema := cfg.Generate.ResolvedSchema()
	if schema != nil {
		return datagen.NewDocumentGenerator(schema)
	}
	return datagen.NewOrderGenerator(cfg.Generate.Enums()), nil
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate sample data and populate the database",
	RunE:  runGenerate,
}

func init() {
	rootCmd.AddCommand(generateCmd)
}

func runGenerate(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(configFile)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	ctx := context.Background()
	client, err := driver.Connect(ctx, cfg.Connection)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer client.Disconnect(ctx)

	coll := client.Collection(cfg.Generate.Collection)

	total := cfg.Generate.Count

	existing, err := coll.EstimatedDocumentCount(ctx)
	if err != nil {
		return fmt.Errorf("counting documents: %w", err)
	}

	if existing >= int64(total) {
		fmt.Printf("  Collection already has %d documents (requested %d), skipping generation.\n", existing, total)
	} else {
		gen, err := buildGenerator(cfg)
		if err != nil {
			return fmt.Errorf("building generator: %w", err)
		}

		remaining := total - int(existing)
		if existing > 0 {
			fmt.Printf("  Collection has %d documents, inserting %d more to reach %d.\n", existing, remaining, total)
		}

		batchSize := cfg.Generate.BatchSize
		concurrency := cfg.Generate.Concurrency

		var inserted int64
		start := time.Now()

		batches := make(chan int, concurrency*2)
		go func() {
			left := remaining
			for left > 0 {
				size := batchSize
				if left < size {
					size = left
				}
				batches <- size
				left -= size
			}
			close(batches)
		}()

		var wg sync.WaitGroup
		errCh := make(chan error, concurrency)

		var tickerDone chan struct{}
		if verbose {
			tickerDone = make(chan struct{})
			go func() {
				ticker := time.NewTicker(5 * time.Second)
				defer ticker.Stop()
				var lastCount int64
				lastTime := start
				for {
					select {
					case <-tickerDone:
						return
					case now := <-ticker.C:
						cur := atomic.LoadInt64(&inserted)
						dt := now.Sub(lastTime).Seconds()
						rate := float64(cur-lastCount) / dt
						elapsed := now.Sub(start)
						fmt.Printf("\n  [%s] %d / %d docs | %.0f docs/sec (current) | %.0f docs/sec (avg)",
							elapsed.Round(time.Second), cur, remaining, rate, float64(cur)/elapsed.Seconds())
						lastCount = cur
						lastTime = now
					}
				}
			}()
		}

		for i := 0; i < concurrency; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for size := range batches {
					docs := gen.GenerateBatch(size)
					_, err := coll.InsertMany(ctx, docs)
					if err != nil {
						errCh <- err
						return
					}
					count := atomic.AddInt64(&inserted, int64(size))
					if !verbose {
						fmt.Printf("\r  Inserted %d / %d documents", count, remaining)
					}
				}
			}()
		}

		wg.Wait()
		if tickerDone != nil {
			close(tickerDone)
		}
		close(errCh)

		if err := <-errCh; err != nil {
			return fmt.Errorf("inserting documents: %w", err)
		}

		elapsed := time.Since(start)
		rate := float64(inserted) / elapsed.Seconds()
		fmt.Printf("\n  Done: %d documents in %s (%.0f docs/sec)\n", inserted, elapsed.Round(time.Millisecond), rate)
	}

	if len(cfg.Bench.Operations) > 0 {
		indexes := workload.DeriveIndexes(cfg.Bench.Operations)
		if len(indexes) > 0 {
			indexCtx, indexCancel := context.WithTimeout(context.Background(), 30*time.Minute)
			defer indexCancel()
			created, err := workload.EnsureIndexes(indexCtx, coll, indexes)
			if err != nil {
				return fmt.Errorf("ensuring indexes: %w", err)
			}
			if created > 0 {
				fmt.Printf("  Created %d new indexes.\n", created)
			} else {
				fmt.Println("  All required indexes already exist, skipping.")
			}
		}
	}

	return nil
}
