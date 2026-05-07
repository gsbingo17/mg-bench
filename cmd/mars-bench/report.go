package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/test-mars/mars-bench/internal/report"
)

var reportCmd = &cobra.Command{
	Use:   "report [result-files...]",
	Short: "Analyze and compare benchmark result files",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runReport,
}

func init() {
	rootCmd.AddCommand(reportCmd)
}

func runReport(cmd *cobra.Command, args []string) error {
	if len(args) == 1 {
		result, err := report.LoadResult(args[0])
		if err != nil {
			return err
		}
		fmt.Print(report.FormatSingle(result))
		return nil
	}

	r1, err := report.LoadResult(args[0])
	if err != nil {
		return err
	}
	r2, err := report.LoadResult(args[1])
	if err != nil {
		return err
	}
	fmt.Print(report.FormatComparison(r1, r2))
	return nil
}
