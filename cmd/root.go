package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "loganalyzer",
	Short: "A CLI tool to analyze log files concurrently.",
	Long:  `GoLog Analyzer is a powerful and fast CLI tool built in Go to help system administrators analyze multiple log files from various sources in parallel.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
