package main

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/packages"
)

// LoadPackages loads Go packages from the specified patterns with full type information
func LoadPackages(patterns []string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedTypes |
			packages.NeedTypesInfo |
			packages.NeedSyntax |
			packages.NeedName |
			packages.NeedFiles |
			packages.NeedImports,
		Tests: false,
	}

	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, fmt.Errorf("failed to load packages: %w", err)
	}

	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no packages found for patterns: %v", patterns)
	}

	// Check for package loading errors
	if err := ValidatePackages(pkgs); err != nil {
		return nil, err
	}

	return pkgs, nil
}

// ValidatePackages checks if packages loaded successfully and reports errors
func ValidatePackages(pkgs []*packages.Package) error {
	var errs []string

	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			for _, pkgErr := range pkg.Errors {
				errs = append(errs, fmt.Sprintf("%s: %v", pkg.PkgPath, pkgErr))
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("package loading errors:\n%s", strings.Join(errs, "\n"))
	}

	return nil
}

// FilterNonTestPackages filters out test packages from the list
func FilterNonTestPackages(pkgs []*packages.Package) []*packages.Package {
	var filtered []*packages.Package
	for _, pkg := range pkgs {
		// Skip test packages (packages with _test suffix)
		if strings.HasSuffix(pkg.PkgPath, "_test") {
			continue
		}
		filtered = append(filtered, pkg)
	}
	return filtered
}

// CountFiles returns the total number of Go files in the packages
func CountFiles(pkgs []*packages.Package) int {
	count := 0
	for _, pkg := range pkgs {
		count += len(pkg.Syntax)
	}
	return count
}
