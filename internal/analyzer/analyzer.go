package analyzer

import (
	"bufio"
	"errors"
	"fmt"
	"loganalyzer/internal/config"
	"math/rand"
	"os"
	"strings"
	"time"
)

type FileNotFoundError struct {
	Path string
}

func (e *FileNotFoundError) Error() string {
	return fmt.Sprintf("file not found: %s", e.Path)
}

type ParsingError struct {
	Path string
	Line int
}

func (e *ParsingError) Error() string {
	return fmt.Sprintf("parsing error in file %s at line %d", e.Path, e.Line)
}

type AnalysisResult struct {
	LogID        string `json:"log_id"`
	FilePath     string `json:"file_path"`
	Status       string `json:"status"`
	Message      string `json:"message"`
	ErrorDetails string `json:"error_details,omitempty"`
}

func AnalyzeLog(logSource config.LogSource) (*AnalysisResult, error) {
	file, err := os.Open(logSource.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &FileNotFoundError{Path: logSource.Path}
		}
		return nil, err
	}
	defer file.Close()

	time.Sleep(time.Duration(50+rand.Intn(150)) * time.Microsecond)

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		var parsingErr *ParsingError
		switch logSource.Type {
		case "nginx-access":
			if !strings.Contains(line, "HTTP/") {
				parsingErr = &ParsingError{Path: logSource.Path, Line: lineNumber}
			}
		case "mysql-error":
			if strings.Contains(line, "ERROR") {
				parsingErr = &ParsingError{Path: logSource.Path, Line: lineNumber}
			}
		case "custom-app":
			if strings.Contains(line, "INVALID_LINE") || strings.Contains(line, "ERROR") {
				parsingErr = &ParsingError{Path: logSource.Path, Line: lineNumber}
			}
		}

		if parsingErr != nil {
			return nil, parsingErr
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return &AnalysisResult{
		LogID:    logSource.ID,
		FilePath: logSource.Path,
		Status:   "OK",
		Message:  "Analysis completed successfully.",
	}, nil
}

func HandleError(err error) {
	var fileNotFound *FileNotFoundError
	var parsingErr *ParsingError

	if errors.As(err, &fileNotFound) {
		fmt.Printf("Custom File Not Found Error: %s\n", fileNotFound.Error())
	} else if errors.As(err, &parsingErr) {
		fmt.Printf("Custom Parsing Error: %s\n", parsingErr.Error())
	} else {
		fmt.Printf("Generic Error: %s\n", err.Error())
	}
}
