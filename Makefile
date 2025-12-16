# Janus - Cross-Platform Network Ping Tool
# Makefile for development and build automation

.PHONY: all build build-linux build-linux-arm64 build-linux-arm \
        build-windows build-windows-arm64 build-darwin build-darwin-arm64 \
        build-freebsd build-openbsd build-all \
        test test-unit test-cover lint fmt vet clean \
        run install checksums release version help

# Variables
BINARY_NAME := janus
BINARY_DIR := bin
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS := -ldflags "-s -w -X github.com/keremgok/janus/internal/cli.Version=$(VERSION) -X github.com/keremgok/janus/internal/cli.BuildTime=$(BUILD_TIME) -X github.com/keremgok/janus/internal/cli.Commit=$(COMMIT)"

# OS/Arch detection
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)

# Binary suffix (.exe for windows, empty for others)
ifeq ($(GOOS),windows)
    BINARY_SUFFIX := .exe
else
    BINARY_SUFFIX :=
endif

# Binary name with OS/Arch suffix
BINARY := $(BINARY_NAME)-$(GOOS)-$(GOARCH)$(BINARY_SUFFIX)

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := gofmt
GOLINT := golangci-lint

# Default target
all: build

# ==================== BUILD TARGETS ====================

# Build for current platform
build:
	@echo "Building $(BINARY_NAME) ($(GOOS)/$(GOARCH))..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY) ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY)"

# ==================== CROSS-COMPILATION ====================
# Note: CGO_ENABLED=0 ensures zero-dependency static binaries

build-linux:
	@echo "Building $(BINARY_NAME) for Linux (amd64)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-linux-amd64"

build-linux-arm64:
	@echo "Building $(BINARY_NAME) for Linux (arm64)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-linux-arm64"

build-linux-arm:
	@echo "Building $(BINARY_NAME) for Linux (arm)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-linux-arm ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-linux-arm"

build-windows:
	@echo "Building $(BINARY_NAME) for Windows (amd64)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-windows-amd64.exe"

build-windows-arm64:
	@echo "Building $(BINARY_NAME) for Windows (arm64)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-windows-arm64.exe ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-windows-arm64.exe"

build-darwin:
	@echo "Building $(BINARY_NAME) for macOS (amd64)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-darwin-amd64"

build-darwin-arm64:
	@echo "Building $(BINARY_NAME) for macOS (arm64/Apple Silicon)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-darwin-arm64"

build-freebsd:
	@echo "Building $(BINARY_NAME) for FreeBSD (amd64)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-freebsd-amd64 ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-freebsd-amd64"

build-openbsd:
	@echo "Building $(BINARY_NAME) for OpenBSD (amd64)..."
	@mkdir -p $(BINARY_DIR)
	CGO_ENABLED=0 GOOS=openbsd GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-openbsd-amd64 ./cmd/janus
	@echo "Created: $(BINARY_DIR)/$(BINARY_NAME)-openbsd-amd64"

build-all: build-linux build-linux-arm64 build-linux-arm build-windows build-windows-arm64 build-darwin build-darwin-arm64 build-freebsd build-openbsd
	@echo ""
	@echo "All platform binaries built successfully!"
	@echo "Binaries available in $(BINARY_DIR)/"
	@ls -la $(BINARY_DIR)/

# ==================== TESTING ====================

test: test-unit
	@echo "All tests completed"

test-unit:
	@echo "Running unit tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-cover:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out -covermode=atomic ./...
	$(GOCMD) tool cover -func=coverage.out

# ==================== CODE QUALITY ====================

lint:
	@echo "Running linter..."
	$(GOLINT) run ./...

fmt:
	@echo "Formatting code..."
	$(GOFMT) -s -w .
	$(GOCMD) mod tidy

vet:
	@echo "Running go vet..."
	$(GOCMD) vet ./...

check: fmt vet test
	@echo "All checks passed"

# ==================== CLEAN ====================

clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html
	rm -f $(BINARY_NAME) $(BINARY_NAME).exe
	@echo "Cleaned"

# ==================== RUN & INSTALL ====================

run: build
	@echo "Running $(BINARY_NAME)..."
	./$(BINARY_DIR)/$(BINARY) --help

install: build
	@echo "Installing $(BINARY_NAME) to $(GOPATH)/bin..."
	cp $(BINARY_DIR)/$(BINARY) $(GOPATH)/bin/$(BINARY_NAME)$(BINARY_SUFFIX)
	@echo "Installed: $(GOPATH)/bin/$(BINARY_NAME)$(BINARY_SUFFIX)"

# ==================== RELEASE ====================

checksums:
	@echo "Generating checksums..."
	@cd $(BINARY_DIR) && sha256sum $(BINARY_NAME)-* > checksums.txt
	@echo "Checksums saved to $(BINARY_DIR)/checksums.txt"
	@cat $(BINARY_DIR)/checksums.txt

release: clean build-all checksums
	@echo ""
	@echo "Release artifacts ready in $(BINARY_DIR)/"

# ==================== DEPENDENCIES ====================

deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) verify
	@echo "Verifying zero-dependency (go.sum should be empty or minimal)..."
	@wc -l go.sum 2>/dev/null || echo "go.sum not found (good - zero deps)"

tidy:
	@echo "Tidying modules..."
	$(GOMOD) tidy

# ==================== VERSION ====================

version:
	@echo "$(BINARY_NAME) build information:"
	@echo "  Version:    $(VERSION)"
	@echo "  Commit:     $(COMMIT)"
	@echo "  Build Time: $(BUILD_TIME)"

# ==================== HELP ====================

help:
	@echo ""
	@echo "Janus - Cross-Platform Network Ping Tool"
	@echo "========================================="
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Build targets:"
	@echo "  build              Build for current platform"
	@echo "  build-all          Build for all supported platforms"
	@echo ""
	@echo "Cross-compilation targets:"
	@echo "  build-linux        Build for Linux (amd64)"
	@echo "  build-linux-arm64  Build for Linux (arm64)"
	@echo "  build-linux-arm    Build for Linux (arm)"
	@echo "  build-windows      Build for Windows (amd64)"
	@echo "  build-windows-arm64 Build for Windows (arm64)"
	@echo "  build-darwin       Build for macOS (amd64/Intel)"
	@echo "  build-darwin-arm64 Build for macOS (arm64/Apple Silicon)"
	@echo "  build-freebsd      Build for FreeBSD (amd64)"
	@echo "  build-openbsd      Build for OpenBSD (amd64)"
	@echo ""
	@echo "Test targets:"
	@echo "  test               Run all tests"
	@echo "  test-unit          Run unit tests with coverage"
	@echo "  test-cover         Run tests with coverage report"
	@echo ""
	@echo "Code quality:"
	@echo "  lint               Run golangci-lint"
	@echo "  fmt                Format code and tidy modules"
	@echo "  vet                Run go vet"
	@echo "  check              Run fmt, vet, and test"
	@echo ""
	@echo "Run & Install:"
	@echo "  run                Build and run with --help"
	@echo "  install            Install to GOPATH/bin"
	@echo ""
	@echo "Release:"
	@echo "  release            Build all platforms + checksums"
	@echo "  checksums          Generate SHA256 checksums"
	@echo ""
	@echo "Other:"
	@echo "  deps               Download and verify dependencies"
	@echo "  tidy               Run go mod tidy"
	@echo "  version            Show version info"
	@echo "  clean              Remove build artifacts"
	@echo "  help               Show this help message"
	@echo ""
	@echo "Supported platforms:"
	@echo "  - Linux (amd64, arm64, arm)"
	@echo "  - Windows (amd64, arm64)"
	@echo "  - macOS (amd64, arm64/Apple Silicon)"
	@echo "  - FreeBSD (amd64)"
	@echo "  - OpenBSD (amd64)"
	@echo ""
