package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	configFile string
	verbose    bool
)

var rootCmd = &cobra.Command{
	Use:   "mars-bench",
	Short: "Benchmark tool for Firestore MongoDB performance testing",
	Long: `mars-bench is a comprehensive benchmarking tool for testing
Firestore MongoDB performance with configurable workloads and detailed metrics.`,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "benchmark.yaml", "config file path")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
