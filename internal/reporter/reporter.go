package reporter

import (
	"encoding/json"
	"os"
	"path/filepath"

	"loganalyzer/internal/analyzer"
)

func WriteReport(path string, results []analyzer.AnalysisResult) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}