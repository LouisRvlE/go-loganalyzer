package cmd

import (
	"errors"
	"fmt"
	"log"
	"loganalyzer/internal/analyzer"
	"loganalyzer/internal/config"
	"loganalyzer/internal/reporter"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

var (
	configPath string
	outputPath string
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze log files based on a config file.",
	Long:  `Analyzes a list of log files specified in a JSON configuration file. It processes them concurrently and outputs a report.`,
	Run: func(cmd *cobra.Command, args []string) {
		configs, err := config.LoadConfig(configPath)
		if err != nil {
			log.Fatalf("Failed to load config: %v", err)
		}

		var wg sync.WaitGroup
		resultsChan := make(chan analyzer.AnalysisResult, len(configs))

		for _, conf := range configs {
			wg.Add(1)
			go func(logSource config.LogSource) {
				defer wg.Done()
				result, err := analyzer.AnalyzeLog(logSource)
				if err != nil {
					var fileNotFound *analyzer.FileNotFoundError
					var parsingErr *analyzer.ParsingError

					if errors.As(err, &fileNotFound) {
						resultsChan <- analyzer.AnalysisResult{
							LogID:        logSource.ID,
							FilePath:     logSource.Path,
							Status:       "FAILED",
							Message:      "File not found.",
							ErrorDetails: err.Error(),
						}
					} else if errors.As(err, &parsingErr) {
						resultsChan <- analyzer.AnalysisResult{
							LogID:        logSource.ID,
							FilePath:     logSource.Path,
							Status:       "FAILED",
							Message:      "Error parsing log file.",
							ErrorDetails: err.Error(),
						}
					} else {
						resultsChan <- analyzer.AnalysisResult{
							LogID:        logSource.ID,
							FilePath:     logSource.Path,
							Status:       "FAILED",
							Message:      "An unexpected error occurred.",
							ErrorDetails: err.Error(),
						}
					}
				} else {
					resultsChan <- *result
				}
			}(conf)
		}

		wg.Wait()
		close(resultsChan)

		var results []analyzer.AnalysisResult
		for result := range resultsChan {
			results = append(results, result)
			fmt.Printf("ID: %s, Path: %s, Status: %s, Message: %s", result.LogID, result.FilePath, result.Status, result.Message)
			if result.ErrorDetails != "" {
				fmt.Printf(", Error: %s", result.ErrorDetails)
			}
			fmt.Println()
		}

		if outputPath != "" {
			if strings.HasSuffix(outputPath, "/") {
				date := time.Now().Format("060102")
				filename := fmt.Sprintf("%s_report.json", date)
				outputPath = filepath.Join(outputPath, filename)
			}
			if err := reporter.WriteReport(outputPath, results); err != nil {
				log.Fatalf("Failed to write report: %v", err)
			}
			fmt.Printf("\nReport successfully saved to %s\n", outputPath)
		}
	},
}

func init() {
	rootCmd.AddCommand(analyzeCmd)
	analyzeCmd.Flags().StringVarP(&configPath, "config", "c", "", "Path to the JSON configuration file (required)")
	analyzeCmd.MarkFlagRequired("config")
	analyzeCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Path to the output JSON report file")
}
