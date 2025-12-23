# Temporal Type Checker

[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/temporal-checker)](https://goreportcard.com/report/github.com/yourusername/temporal-checker)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/github/go-mod/go-version/yourusername/temporal-checker)](https://golang.org/doc/devel/release.html)

A static analysis tool for [Temporal](https://temporal.io) workflows that detects type mismatches in activity and workflow calls before they cause runtime errors.

## Why This Tool?

Temporal workflows use dynamic invocation and serialization, which can hide type errors until runtime. This tool uses Go's type system to catch common mistakes:

- ❌ **Passing wrong types** to activities
- ❌ **Pointer depth mismatches** (`**T` instead of `*T`)
- ❌ **Missing or extra arguments**
- ❌ **Result type mismatches** in `.Get()` calls
- ❌ **Non-existent activity references**

## Features

✅ **Temporal-aware** - Understands Temporal's serialization patterns
✅ **Flexible** - Configurable strictness levels
✅ **Fast** - Uses Go's native type checking infrastructure
✅ **CI-friendly** - JSON output and exit codes for automation
✅ **Zero runtime overhead** - Static analysis only

## Installation

### Using `go install`

```bash
go install github.com/yourusername/temporal-checker@latest
```

### From source

```bash
git clone https://github.com/yourusername/temporal-checker.git
cd temporal-checker
go build -o temporal-checker
```

### Using Docker

```bash
docker run --rm -v $(pwd):/app ghcr.io/yourusername/temporal-checker:latest
```

## Quick Start

```bash
# Analyze current directory
temporal-checker

# Analyze specific package
temporal-checker -path=./workflows/...

# Lenient mode (recommended for existing projects)
temporal-checker -strict=false

# CI/CD mode with JSON output
temporal-checker -format=json -fail-on-error
```

## Usage

```
temporal-checker [flags]

Flags:
  -path string
        Path pattern to analyze (default "./...")
  -v    Enable verbose output
  -format string
        Output format: text or json (default "text")
  -out string
        Write output to file (default stdout)
  -strict
        Strict type checking (default true)
  -fail-on-error
        Exit with code 1 if errors found
  -version
        Print version and exit
  -h    Show help message
```

## Examples

### Basic Usage

```go
// ❌ This will be caught
var organization *structs.Organization
workflow.ExecuteActivity(ctx, activities.Process, &organization) // Passing **T instead of *T

// ✅ Correct
workflow.ExecuteActivity(ctx, activities.Process, organization)
```

### Argument Count Mismatch

```go
// Activity expects 2 arguments
func (a *Activities) Process(ctx context.Context, orgID string, userID string) error

// ❌ Missing argument
workflow.ExecuteActivity(ctx, activities.Process, "org-123")

// ✅ Correct
workflow.ExecuteActivity(ctx, activities.Process, "org-123", "user-456")
```

### Result Type Mismatch

```go
// Activity returns *Result
func (a *Activities) GetData(ctx context.Context) (*Result, error)

// ❌ Wrong result type
var result Result
workflow.ExecuteActivity(ctx, activities.GetData).Get(ctx, &result)

// ✅ Correct
var result *Result
workflow.ExecuteActivity(ctx, activities.GetData).Get(ctx, &result)
```

## Configuration

### Strict Mode (Default)

Enforces exact type matching, including pointer depths:

```bash
temporal-checker -strict=true
```

- ❌ Flags `*T` vs `T` mismatches
- ❌ Strict about all type differences
- ✅ Recommended for new projects

### Lenient Mode

Allows Temporal-compatible type flexibility:

```bash
temporal-checker -strict=false
```

- ✅ Allows `*T` vs `T` (one-level pointer differences)
- ✅ Allows `[]interface{}` to `[]ConcreteType`
- ✅ Allows `nil` for pointer/slice/map parameters
- ✅ Recommended for existing projects

## CI/CD Integration

### GitHub Actions

```yaml
name: Temporal Type Check
on: [push, pull_request]

jobs:
  type-check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'

      - name: Install temporal-checker
        run: go install github.com/yourusername/temporal-checker@latest

      - name: Run type checker
        run: temporal-checker -format=json -fail-on-error
```

### Pre-commit Hook

```bash
#!/bin/bash
# .git/hooks/pre-commit

temporal-checker -fail-on-error || {
    echo "Temporal type check failed. Please fix errors before committing."
    exit 1
}
```

### Makefile

```makefile
.PHONY: check-temporal
check-temporal:
	temporal-checker -path=./...

.PHONY: check-temporal-ci
check-temporal-ci:
	temporal-checker -format=json -out=temporal-results.json -fail-on-error
```

## Output Formats

### Text (Default)

Human-readable output with clear error messages:

```
[1] /path/to/file.go:154:71
    Error: Argument #1 type mismatch in ProcessOrganization
    Pattern: ExecuteActivity
    Expected type: *structs.Organization
    Actual type:   **structs.Organization
    Fix: Remove one '&' from argument #1
Pointer depth mismatch: expected 1 pointer level(s), got 2 pointer level(s)
```

### JSON

Machine-readable for tooling integration:

```json
{
  "errors": [
    {
      "File": "/path/to/file.go",
      "Line": 154,
      "Column": 71,
      "Pattern": "ExecuteActivity",
      "Message": "Argument #1 type mismatch in ProcessOrganization",
      "Expected": "*structs.Organization",
      "Actual": "**structs.Organization",
      "Fix": "Remove one '&' from argument #1"
    }
  ],
  "summary": {
    "errorCount": 1,
    "warningCount": 0
  }
}
```

## What It Checks

### ✅ Argument Types

Validates that arguments match the activity/workflow function signature:

- Type compatibility
- Pointer depth correctness
- Argument count

### ✅ Result Types

Ensures `.Get()` result variables match return types:

- Correct pointer depth
- Type matching
- Temporal serialization compatibility

### ✅ Activity Existence

Verifies that referenced activities are defined and accessible.

### ✅ Context Types

Validates proper context usage:
- `workflow.Context` for workflows
- `context.Context` for activities

## Temporal-Aware Features

The tool understands Temporal's serialization patterns:

### Allowed Conversions

✅ `[]interface{}` → `[]ConcreteType`
✅ `interface{}` → any concrete type
✅ `map[string]interface{}` → struct
✅ `nil` → any pointer/slice/map/interface

These are common patterns when working with Temporal's JSON serialization.

## Limitations

- Cannot validate string-based activity names (e.g., `"ActivityName"`)
- Requires compilable Go code
- Does not validate business logic or workflow correctness
- Does not check Temporal-specific issues (determinism, side effects, etc.)

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [golang.org/x/tools/go/packages](https://pkg.go.dev/golang.org/x/tools/go/packages)
- Inspired by the need for better type safety in Temporal workflows
- Thanks to the Temporal community for feedback and testing

## Support

- 🐛 [Report a bug](https://github.com/yourusername/temporal-checker/issues)
- 💡 [Request a feature](https://github.com/yourusername/temporal-checker/issues)
- 💬 [Ask a question](https://github.com/yourusername/temporal-checker/discussions)

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for version history.

---

Made with ❤️ for the Temporal community
