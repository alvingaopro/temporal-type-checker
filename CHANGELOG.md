# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2025-01-XX

### Added
- Initial release of Temporal Type Checker
- Static type checking for Temporal workflow calls
- Support for `ExecuteActivity`, `ExecuteLocalActivity`, and `ExecuteChildWorkflow`
- Argument type validation with pointer depth checking
- Result type validation for `.Get()` calls
- Activity existence verification
- Context type validation
- Temporal-aware type compatibility
  - `[]interface{}` to `[]ConcreteType` conversions
  - `interface{}` to concrete type conversions
  - `map[string]interface{}` to struct conversions
  - `nil` value handling for pointer types
- Configurable strictness levels (`--strict` flag)
- Multiple output formats (text, JSON)
- Verbose mode for detailed analysis
- CI/CD integration support with `--fail-on-error`
- Comprehensive error messages with suggested fixes

### Features
- **Lenient Mode**: Allows one-level pointer depth differences common in Temporal
- **Nil Handling**: Properly recognizes `nil` as valid for pointer/slice/map parameters
- **Performance**: Fast analysis using Go's native type checking infrastructure
- **Zero Dependencies**: Minimal external dependencies (only golang.org/x/tools)

## [0.1.0] - 2024-12-XX

### Added
- Initial prototype and testing

[Unreleased]: https://github.com/yourusername/temporal-checker/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/yourusername/temporal-checker/releases/tag/v1.0.0
[0.1.0]: https://github.com/yourusername/temporal-checker/releases/tag/v0.1.0
