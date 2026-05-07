package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/test-mars/mars-bench/internal/config"
	"github.com/test-mars/mars-bench/internal/driver"
	"github.com/test-mars/mars-bench/internal/metrics"
	"github.com/test-mars/mars-bench/internal/report"
	"github.com/test-mars/mars-bench/internal/workload"
)

var (
	outputFile string
	logQueries bool
)

var benchCmd = &cobra.Command{
	Use:   "bench",
	Short: "Run workload benchmarks",
	RunE:  runBench,
}

func init() {
	benchCmd.Flags().StringVarP(&outputFile, "output", "o", "", "output file for results JSON (default: results-<timestamp>.json)")
	benchCmd.Flags().BoolVar(&logQueries, "log-queries", false, "print every executed query with resolved parameters")
	rootCmd.AddCommand(benchCmd)
}

func runBench(cmd *cobra.Command, args []string) error {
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

	coll := client.Collection(cfg.Bench.Collection)

	docGen, err := buildGenerator(cfg)
	if err != nil {
		return fmt.Errorf("building generator: %w", err)
	}

	engine, err := workload.NewEngine(coll, cfg.Bench, docGen, verbose, logQueries)
	if err != nil {
		return fmt.Errorf("creating engine: %w", err)
	}

	summary, err := engine.Run(ctx)
	if err != nil {
		return fmt.Errorf("running benchmark: %w", err)
	}

	fmt.Print(metrics.FormatFinal(summary))

	if outputFile == "" {
		outputFile = fmt.Sprintf("results-%s.json", time.Now().Format("2006-01-02T15-04-05"))
	}

	if err := report.WriteJSON(outputFile, summary, cfg); err != nil {
		return fmt.Errorf("writing results: %w", err)
	}
	fmt.Printf("\n  Results written to %s\n", outputFile)

	return nil
}
