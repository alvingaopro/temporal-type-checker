# Contributing to Temporal Type Checker

Thank you for your interest in contributing! This document provides guidelines for contributing to the project.

## Code of Conduct

By participating in this project, you agree to maintain a respectful and inclusive environment for everyone.

## How to Contribute

### Reporting Bugs

Before creating a bug report, please check existing issues to avoid duplicates.

**When filing a bug report, include:**
- Clear description of the issue
- Steps to reproduce
- Expected vs actual behavior
- Go version and OS
- Sample code that demonstrates the issue
- Output from running with `-v` flag

### Suggesting Features

Feature requests are welcome! Please provide:
- Clear use case and motivation
- Proposed API/interface (if applicable)
- Examples of how it would be used
- Consideration of backward compatibility

### Pull Requests

1. **Fork and clone** the repository
2. **Create a branch** for your changes
3. **Make your changes** with clear, focused commits
4. **Add tests** for new functionality
5. **Run tests** and ensure they pass
6. **Update documentation** as needed
7. **Submit a pull request**

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Git

### Getting Started

```bash
# Clone your fork
git clone https://github.com/yourusername/temporal-checker.git
cd temporal-checker

# Install dependencies
go mod download

# Build the tool
go build -o temporal-checker

# Run tests
go test ./...

# Run the tool
./temporal-checker -path=./...
```

## Project Structure

```
temporal-checker/
├── main.go           # CLI entry point
├── analyzer.go       # Analysis orchestration
├── patterns.go       # AST pattern detection
├── validators.go     # Type validation logic
├── reporter.go       # Error reporting
├── loader.go         # Package loading
├── types.go          # Data structures
└── README.md         # Documentation
```

## Coding Guidelines

### Style

- Follow standard Go conventions
- Run `gofmt` before committing
- Use meaningful variable and function names
- Add comments for exported functions
- Keep functions focused and small

### Testing

- Add unit tests for new validation rules
- Include integration tests for new features
- Test both positive and negative cases
- Ensure test coverage doesn't decrease

Example test:

```go
func TestValidateArguments(t *testing.T) {
    // Test case setup
    cs := &CallSite{...}

    // Run validation
    errors := validateArguments(cs, funcSig, true)

    // Assertions
    if len(errors) != expectedCount {
        t.Errorf("expected %d errors, got %d", expectedCount, len(errors))
    }
}
```

### Documentation

- Update README.md for user-facing changes
- Add inline comments for complex logic
- Include examples in documentation
- Update CHANGELOG.md

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestValidateArguments

# Verbose output
go test -v ./...
```

## Commit Messages

Use clear, descriptive commit messages:

```
Add support for variadic function validation

- Implement variadic parameter type checking
- Add tests for variadic functions
- Update documentation with examples

Fixes #123
```

**Format:**
- First line: Brief summary (50 chars or less)
- Blank line
- Detailed explanation (wrap at 72 chars)
- Reference related issues

## Pull Request Process

1. **Update documentation** for any user-facing changes
2. **Add tests** that cover your changes
3. **Ensure CI passes** (tests, linting, builds)
4. **Request review** from maintainers
5. **Address feedback** promptly
6. **Squash commits** if requested

### PR Checklist

- [ ] Tests added/updated
- [ ] Documentation updated
- [ ] CHANGELOG.md updated
- [ ] Commits are clear and well-organized
- [ ] CI checks pass
- [ ] No unnecessary dependencies added

## Release Process

Releases are managed by maintainers:

1. Update version in `main.go`
2. Update CHANGELOG.md
3. Create git tag: `git tag v1.2.3`
4. Push tag: `git push origin v1.2.3`
5. GitHub Actions builds and publishes release

## Questions?

- Open a [Discussion](https://github.com/yourusername/temporal-checker/discussions) for questions
- Check existing issues and discussions first
- Be patient and respectful

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

Thank you for contributing! 🎉
