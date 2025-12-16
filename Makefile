VERSION := 0.1.0
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S' 2>/dev/null || echo "unknown")
LDFLAGS := -ldflags "-X github.com/keremgok/janus/internal/cli.Version=$(VERSION) -X github.com/keremgok/janus/internal/cli.Commit=$(COMMIT) -X github.com/keremgok/janus/internal/cli.BuildTime=$(BUILD_TIME) -s -w"

PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64 freebsd/amd64 openbsd/amd64

.PHONY: all build build-all clean test lint install

all: build

build:
	go build $(LDFLAGS) -o bin/janus ./cmd/janus

build-windows:
	go build $(LDFLAGS) -o bin/janus.exe ./cmd/janus

build-all:
	@for platform in $(PLATFORMS); do \
		GOOS=$${platform%/*} GOARCH=$${platform#*/} \
		go build $(LDFLAGS) -o bin/janus-$${platform%/*}-$${platform#*/}$$(if [ "$${platform%/*}" = "windows" ]; then echo ".exe"; fi) ./cmd/janus; \
	done

test:
	go test -v -race ./...

lint:
	golangci-lint run

clean:
	rm -rf bin/

install:
	go install $(LDFLAGS) ./cmd/janus

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy
