package main

import (
	"flag"
	"fmt"
	"os"
)

const (
	version = "1.0.0"
)

var (
	// Command-line flags
	pathFlag    = flag.String("path", "./...", "Path pattern to analyze (e.g., ./..., ./cosellv2/..., ./partner/aws)")
	verboseFlag = flag.Bool("v", false, "Enable verbose output")
	formatFlag  = flag.String("format", "text", "Output format: text or json")
	outputFlag  = flag.String("out", "", "Write output to file (default: stdout)")
	failOnFlag  = flag.Bool("fail-on-error", false, "Exit with non-zero code if errors found")
	strictFlag  = flag.Bool("strict", true, "Strict type checking (disable to allow Temporal-compatible pointer flexibility)")
	versionFlag = flag.Bool("version", false, "Print version and exit")
	helpFlag    = flag.Bool("h", false, "Show help message")
)

func main() {
	flag.Usage = usage
	flag.Parse()

	// Handle version flag
	if *versionFlag {
		fmt.Printf("temporal-checker version %s\n", version)
		os.Exit(0)
	}

	// Handle help flag
	if *helpFlag {
		usage()
		os.Exit(0)
	}

	// Validate format flag
	if *formatFlag != "text" && *formatFlag != "json" {
		fmt.Fprintf(os.Stderr, "Error: invalid format %q (must be 'text' or 'json')\n", *formatFlag)
		os.Exit(2)
	}

	// Run analysis
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Analyze packages
	result, err := AnalyzePath(*pathFlag, *verboseFlag, *strictFlag)
	if err != nil {
		return fmt.Errorf("analysis failed: %w", err)
	}

	// Setup output destination
	output := os.Stdout
	if *outputFlag != "" {
		file, err := os.Create(*outputFlag)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer func() {
			if cerr := file.Close(); cerr != nil && err == nil {
				err = fmt.Errorf("failed to close output file: %w", cerr)
			}
		}()
		output = file
	}

	// Report results
	reporter := NewReporter(*formatFlag, output)
	if err := reporter.Report(result); err != nil {
		return fmt.Errorf("failed to report results: %w", err)
	}

	// Exit with error code if requested and errors found
	if *failOnFlag && result.HasErrors() {
		os.Exit(1)
	}

	return nil
}

func usage() {
	fmt.Fprintf(os.Stderr, `temporal-checker - Static type checker for Temporal workflow calls

This tool analyzes Go code to detect type mismatches in Temporal workflow calls
such as ExecuteActivity, ExecuteLocalActivity, and ExecuteChildWorkflow.

Usage:
  go run ./tools/temporal-checker [flags]

Flags:
`)
	flag.PrintDefaults()

	fmt.Fprintf(os.Stderr, `
Examples:
  # Analyze entire codebase
  go run ./tools/temporal-checker

  # Analyze specific package
  go run ./tools/temporal-checker -path=./cosellv2/...

  # Verbose output
  go run ./tools/temporal-checker -v

  # JSON output
  go run ./tools/temporal-checker -format=json

  # Save output to file
  go run ./tools/temporal-checker -out=temporal-errors.txt

  # For CI/CD integration (exits with code 1 if errors found)
  go run ./tools/temporal-checker -fail-on-error

  # Lenient mode (allows Temporal-compatible pointer flexibility)
  go run ./tools/temporal-checker -strict=false

What it checks:
  ✓ Argument types match function parameters (including pointer depth)
  ✓ .Get() result types match activity return types
  ✓ Referenced activities/workflows exist and are accessible
  ✓ Context parameters are correct type (workflow.Context vs context.Context)

Common errors detected:
  • Passing **T when *T is expected (double pointer bug)
  • Passing *T when T is expected
  • Incorrect result variable type in .Get() call
  • Wrong context type in activity/workflow function
  • Activity method not found

Version: %s
`, version)
}
