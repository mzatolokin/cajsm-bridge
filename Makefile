.PHONY: test test-verbose test-coverage build clean help

# Default target
help:
	@echo "Available targets:"
	@echo "  test          - Run all tests"
	@echo "  test-verbose  - Run tests with verbose output"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  build         - Build the application"
	@echo "  clean         - Clean build artifacts"
	@echo "  help          - Show this help message"

# Run all tests
test:
	go test ./...

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Run tests with coverage report
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Build the application
build:
	go build -o build/cajsm-bridge cmd/cajsm-bridge/main.go

# Clean build artifacts
clean:
	rm -rf build/
	rm -f coverage.out coverage.html
	rm -f *.test

# Run specific package tests
test-mapping:
	go test ./internal/mapping

test-config:
	go test ./internal/config

test-output:
	go test ./internal/output

test-httpx:
	go test ./internal/httpx

test-main:
	go test ./cmd/cajsm-bridge

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Run all checks (format, lint, test)
check: fmt lint test
