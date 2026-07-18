.PHONY: help build-assets build generate generate-uncompressed start lint fix clean

GOLANGCI_LINT := $(shell cd tools && go tool -n golangci-lint 2>/dev/null || echo "go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint")

## help: Show this help message
help:
	@grep -E '^## ' $(MAKEFILE_LIST)

## build-assets: Build CSS and JavaScript assets
build-assets:
	go run ./cmd/build-assets

## build: Build the server binary
build: build-assets
	go build -trimpath -buildvcs=false -ldflags="-s -w" -o insults ./cmd/server

## generate: Generate static site
generate: build-assets
	go run ./cmd/generate

## generate-uncompressed: Generate static site without .gz/.br precompressed files
generate-uncompressed: build-assets
	go run ./cmd/generate -precompress=false

## start: Build and run the server
start: build
	./insults

## lint: Run all Go linters
lint:
	$(GOLANGCI_LINT) run

## fix: Format Go code
fix:
	$(GOLANGCI_LINT) run --fix

## clean: Remove built binaries and build artifacts
clean:
	rm -f insults
	rm -rf build/
