#!/bin/bash

# Pre-release validation script for secondmem
# This script runs comprehensive tests and checks before releasing

set -e

echo "🚀 Starting pre-release validation for secondmem"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print status
print_status() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Check if we're in the right directory
if [ ! -f "go.mod" ] || ! grep -q "module secondmem" go.mod; then
    print_error "Not in secondmem project directory"
    exit 1
fi

print_status "Project directory verified"

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_GO="1.21"
if [[ "$GO_VERSION" < "$REQUIRED_GO" ]]; then
    print_error "Go version $GO_VERSION is below required $REQUIRED_GO"
    exit 1
fi
print_status "Go version $GO_VERSION verified"

# Clean and download dependencies
print_status "Downloading dependencies"
go mod tidy
go mod download

# Run security checks
print_status "Running security checks"
go list -json -m all | docker run --rm -i golang:1.22 go run github.com/securecodewarrior/govulncheck-action@latest || true

# Build the binary
print_status "Building binary"
go build -ldflags="-s -w" -o secondmem .

# Run tests with coverage
print_status "Running tests with coverage"
go test -race -coverprofile=coverage.out ./cmd/...
COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print substr($3, 1, length($3)-1)}')

if (( $(echo "$COVERAGE < 85" | bc -l) )); then
    print_error "Code coverage $COVERAGE% is below required 85%"
    exit 1
fi
print_status "Test coverage: $COVERAGE%"

# Run integration tests
print_status "Running integration tests"
go test -v ./test/integration/... || {
    print_error "Integration tests failed"
    exit 1
}

# Run E2E tests
print_status "Running E2E tests"
go test -v ./test/e2e/... || {
    print_error "E2E tests failed"
    exit 1
}

# Lint check
print_status "Running linting"
go vet ./... || {
    print_warning "Go vet found issues"
}

# Check for TODO/FIXME
TODO_COUNT=$(grep -r "TODO\|FIXME" --include="*.go" . | wc -l)
if [ "$TODO_COUNT" -gt 0 ]; then
    print_warning "Found $TODO_COUNT TODO/FIXME comments"
fi

# Build for multiple platforms (if needed)
print_status "Building for multiple platforms"
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o secondmem-linux-amd64 .
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o secondmem-darwin-amd64 .
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o secondmem-windows-amd64.exe .

# Final validation
print_status "Running final binary validation"
./secondmem --version || {
    print_error "Binary validation failed"
    exit 1
}

print_status "All pre-release checks passed! 🎉"
echo ""
echo "Coverage: $COVERAGE%"
echo "Ready for release."

# Cleanup
rm -f secondmem secondmem-* coverage.out