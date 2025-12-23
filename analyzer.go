package main

import (
	"fmt"

	"golang.org/x/tools/go/packages"
)

// AnalyzePackages analyzes all packages and returns type errors found
func AnalyzePackages(pkgs []*packages.Package, verbose bool, strict bool) *AnalysisResult {
	result := &AnalysisResult{
		Errors:   []TypeError{},
		Warnings: []TypeWarning{},
	}

	totalFiles := 0
	totalCalls := 0

	for _, pkg := range pkgs {
		if verbose {
			fmt.Printf("Analyzing package: %s\n", pkg.PkgPath)
		}

		for _, file := range pkg.Syntax {
			totalFiles++

			// Find all Temporal workflow/activity calls in this file
			callSites := FindTemporalCalls(file, pkg.Types, pkg.TypesInfo, pkg.Fset)

			if verbose && len(callSites) > 0 {
				pos := pkg.Fset.Position(file.Pos())
				fmt.Printf("  Found %d Temporal calls in %s\n", len(callSites), pos.Filename)
			}

			totalCalls += len(callSites)

			// Validate each call site
			for _, callSite := range callSites {
				if verbose && callSite.ActivityFunc == nil {
					pos := pkg.Fset.Position(callSite.CallExpr.Pos())
					fmt.Printf("  Warning: Could not resolve activity function at %s\n", pos)
				}
				errors := ValidateCallSite(callSite, strict)
				result.Errors = append(result.Errors, errors...)
			}
		}
	}

	if verbose {
		fmt.Printf("\nAnalysis complete:\n")
		fmt.Printf("  Packages analyzed: %d\n", len(pkgs))
		fmt.Printf("  Files scanned: %d\n", totalFiles)
		fmt.Printf("  Temporal calls found: %d\n", totalCalls)
		fmt.Printf("  Type errors found: %d\n", len(result.Errors))
		fmt.Printf("  Warnings: %d\n", len(result.Warnings))
		fmt.Println()
	}

	return result
}

// AnalyzePath is a convenience function that loads and analyzes packages from a path pattern
func AnalyzePath(pathPattern string, verbose bool, strict bool) (*AnalysisResult, error) {
	if verbose {
		fmt.Printf("Loading packages from: %s\n", pathPattern)
	}

	pkgs, err := LoadPackages([]string{pathPattern})
	if err != nil {
		return nil, fmt.Errorf("failed to load packages: %w", err)
	}

	if verbose {
		fmt.Printf("Loaded %d packages\n\n", len(pkgs))
	}

	return AnalyzePackages(pkgs, verbose, strict), nil
}
