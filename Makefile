.PHONY: all build install test lint clean help

# Variables
BINARY_NAME=temporal-checker
VERSION?=dev
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION)"

# Default target
all: test build

## build: Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@go build $(LDFLAGS) -o $(BINARY_NAME)

## install: Install the binary
install:
	@echo "Installing $(BINARY_NAME)..."
	@go install $(LDFLAGS)

## test: Run tests
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

## lint: Run linters
lint:
	@echo "Running linters..."
	@golangci-lint run

## fmt: Format code
fmt:
	@echo "Formatting code..."
	@gofmt -s -w .
	@goimports -w .

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -f coverage.txt
	@go clean

## run: Run the tool on current directory
run: build
	@./$(BINARY_NAME) -v

## coverage: Generate and view coverage report
coverage: test
	@go tool cover -html=coverage.txt

## help: Show this help
help:
	@echo "Available targets:"
	@grep -E '^##' $(MAKEFILE_LIST) | sed 's/##//'
