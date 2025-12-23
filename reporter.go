package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Reporter handles formatting and outputting analysis results
type Reporter struct {
	Format string    // "text" or "json"
	Output io.Writer // Output destination
}

// NewReporter creates a new reporter with the specified format
func NewReporter(format string, output io.Writer) *Reporter {
	if output == nil {
		output = os.Stdout
	}
	return &Reporter{
		Format: format,
		Output: output,
	}
}

// Report outputs the analysis results in the configured format
func (r *Reporter) Report(result *AnalysisResult) error {
	switch r.Format {
	case "json":
		return r.reportJSON(result)
	case "text":
		return r.reportText(result)
	default:
		return fmt.Errorf("unsupported output format: %s", r.Format)
	}
}

// reportText outputs results in human-readable text format
func (r *Reporter) reportText(result *AnalysisResult) error {
	if len(result.Errors) == 0 && len(result.Warnings) == 0 {
		_, _ = fmt.Fprintln(r.Output, "✓ No type errors found in Temporal workflow calls")
		return nil
	}

	// Sort errors by file and line number
	sortedErrors := make([]TypeError, len(result.Errors))
	copy(sortedErrors, result.Errors)
	sort.Slice(sortedErrors, func(i, j int) bool {
		if sortedErrors[i].File != sortedErrors[j].File {
			return sortedErrors[i].File < sortedErrors[j].File
		}
		return sortedErrors[i].Line < sortedErrors[j].Line
	})

	// Print errors
	if len(sortedErrors) > 0 {
		_, _ = fmt.Fprintf(r.Output, "Found %d type error(s):\n\n", len(sortedErrors))

		for i, err := range sortedErrors {
			r.printError(err, i+1)
		}
	}

	// Print warnings
	if len(result.Warnings) > 0 {
		_, _ = fmt.Fprintf(r.Output, "\nFound %d warning(s):\n\n", len(result.Warnings))
		for i, warn := range result.Warnings {
			r.printWarning(warn, i+1)
		}
	}

	// Summary
	_, _ = fmt.Fprintln(r.Output, strings.Repeat("=", 80))
	_, _ = fmt.Fprintf(r.Output, "Summary: %d error(s), %d warning(s)\n", len(result.Errors), len(result.Warnings))

	return nil
}

// printError prints a single type error in text format
func (r *Reporter) printError(err TypeError, num int) {
	_, _ = fmt.Fprintf(r.Output, "[%d] %s:%d:%d\n", num, err.File, err.Line, err.Column)
	_, _ = fmt.Fprintf(r.Output, "    Error: %s\n", err.Message)
	_, _ = fmt.Fprintf(r.Output, "    Pattern: %s\n", err.Pattern)

	if err.Expected != "" && err.Actual != "" {
		_, _ = fmt.Fprintf(r.Output, "    Expected type: %s\n", err.Expected)
		_, _ = fmt.Fprintf(r.Output, "    Actual type:   %s\n", err.Actual)
	}

	if err.Fix != "" {
		_, _ = fmt.Fprintf(r.Output, "    Fix: %s\n", err.Fix)
	}

	_, _ = fmt.Fprintln(r.Output)
}

// printWarning prints a single warning in text format
func (r *Reporter) printWarning(warn TypeWarning, num int) {
	_, _ = fmt.Fprintf(r.Output, "[%d] %s:%d:%d\n", num, warn.File, warn.Line, warn.Column)
	_, _ = fmt.Fprintf(r.Output, "    Warning: %s\n", warn.Message)
	_, _ = fmt.Fprintln(r.Output)
}

// reportJSON outputs results in JSON format
func (r *Reporter) reportJSON(result *AnalysisResult) error {
	output := struct {
		Errors   []TypeError   `json:"errors"`
		Warnings []TypeWarning `json:"warnings"`
		Summary  struct {
			ErrorCount   int `json:"errorCount"`
			WarningCount int `json:"warningCount"`
		} `json:"summary"`
	}{
		Errors:   result.Errors,
		Warnings: result.Warnings,
	}

	output.Summary.ErrorCount = len(result.Errors)
	output.Summary.WarningCount = len(result.Warnings)

	encoder := json.NewEncoder(r.Output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}

// PrintSummary prints a brief summary of the analysis
func PrintSummary(result *AnalysisResult, w io.Writer) {
	if w == nil {
		w = os.Stdout
	}

	_, _ = fmt.Fprintln(w, "Analysis Summary:")
	_, _ = fmt.Fprintf(w, "  Errors:   %d\n", len(result.Errors))
	_, _ = fmt.Fprintf(w, "  Warnings: %d\n", len(result.Warnings))

	if result.HasErrors() {
		_, _ = fmt.Fprintln(w, "\n❌ Type errors detected in Temporal workflow calls")
	} else {
		_, _ = fmt.Fprintln(w, "\n✓ No type errors found")
	}
}
