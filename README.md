# GoLog Analyzer

GoLog Analyzer is a powerful and fast CLI tool built in Go to help system administrators analyze multiple log files from various sources in parallel. It's designed for performance and provides clear, structured feedback on each file.

## Features

-   **Concurrent Processing**: Analyzes multiple files in parallel using Go's goroutines for maximum speed.
-   **Custom Error Handling**: Implements specific error types for common issues like "file not found" and "parsing errors" for clearer diagnostics.
-   **Structured Reporting**: Generates a detailed JSON report of the analysis.
-   **Flexible Configuration**: Uses a simple JSON file to configure which logs to analyze.
-   **Robust CLI**: Built with Cobra to provide a user-friendly command-line experience.

## Installation

To build the project, you need to have Go installed on your system.

```sh
# Build the executable
go build -o bin/loganalyzer
```

This will create an executable file named `loganalyzer` in the project directory.

## Usage

1.  **Create a configuration file** (e.g., `config.json`). See the [Configuration](#configuration) section below for details on the format.

2.  **Run the analyzer command**:

    ```sh
    ./loganalyzer analyze --config config.json --output report.json
    ```

3.  **Review the results**:
    -   The progress and summary for each file will be printed to your console.
    -   A detailed `report.json` file will be created with the results of the analysis.

## Commands

The main command is `analyze`.

-   `loganalyzer analyze --config <path-to-config.json>`
    -   Analyzes the log files specified in the config file.
    -   **Flags:**
        -   `--config, -c`: (Required) Path to the JSON configuration file.
        -   `--output, -o`: (Optional) Path to the output JSON report file.

## Configuration

The configuration file is a JSON array where each object represents a log source to be analyzed.

-   `id`: A unique identifier for the log source.
-   `path`: The file path to the log file.
-   `type`: The type of log, which determines the parsing logic (e.g., `nginx-access`, `mysql-error`, `custom-app`).

**Example `config.json`:**

```json
[
    {
        "id": "web-server-1",
        "path": "test_logs/access.log",
        "type": "nginx-access"
    },
    {
        "id": "app-backend-2",
        "path": "test_logs/errors.log",
        "type": "custom-app"
    },
    {
        "id": "db-server-3",
        "path": "test_logs/mysql_error.log",
        "type": "mysql-error"
    },
    {
        "id": "invalid-path",
        "path": "/non/existent/log.log",
        "type": "generic"
    }
]
```

## Example Report

If you use the `--output` flag, a JSON report will be generated.

**Example `report.json`:**

```json
[
    {
        "log_id": "invalid-path",
        "file_path": "/non/existent/log.log",
        "status": "FAILED",
        "message": "File not found.",
        "error_details": "file not found: /non/existent/log.log"
    },
    {
        "log_id": "web-server-1",
        "file_path": "test_logs/access.log",
        "status": "FAILED",
        "message": "Error parsing log file.",
        "error_details": "parsing error in file test_logs/access.log at line 793"
    },
    {
        "log_id": "app-backend-2",
        "file_path": "test_logs/errors.log",
        "status": "OK",
        "message": "Analysis completed successfully."
    }
]
```

## Testing

A test script `test.sh` is included to test the CLI functionality using Bash. It covers various scenarios, including valid commands and error cases.

To run the test script:

1.  **Make the script executable:**

    ```sh
    chmod +x test.sh
    ```

2.  **Execute the script:**
    ```sh
    ./test.sh
    ```

## Code Documentation

The code is organized into the following packages to ensure modularity and maintainability:

-   `main.go`: The entry point of the application.
-   `cmd`: Contains the Cobra CLI command definitions and high-level application flow.
-   `internal/config`: Handles loading and parsing the JSON configuration file.
-   `internal/analyzer`: Contains the core logic for analyzing log files, including custom error types.
-   `internal/reporter`: Handles writing the analysis results to a JSON report file.
