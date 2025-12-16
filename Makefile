.PHONY: all build clean install test lint fmt help container-build container-run

# Binary name
BINARY_NAME=annotate
BINARY_PATH=bin/$(BINARY_NAME)

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt

# Build parameters
BUILD_DIR=bin
CMD_DIR=cmd/annotate
MAIN_FILE=$(CMD_DIR)/main.go

# Version information
VERSION ?= 1.0.0
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.GitCommit=$(GIT_COMMIT) -X main.BuildTime=$(BUILD_TIME)"

# Platforms for cross-compilation
PLATFORMS=linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

all: clean build

## build: Build the binary for current platform
build:
	@echo "Building $(BINARY_NAME) v$(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) $(LDFLAGS) -o $(BINARY_PATH) $(MAIN_FILE)
	@echo "Build complete: $(BINARY_PATH)"

## build-all: Build binaries for all platforms
build-all: clean
	@echo "Building for all platforms..."
	@$(foreach platform,$(PLATFORMS),\
		$(eval OS=$(word 1,$(subst /, ,$(platform)))) \
		$(eval ARCH=$(word 2,$(subst /, ,$(platform)))) \
		echo "Building for $(OS)/$(ARCH)..." && \
		mkdir -p $(BUILD_DIR)/$(OS)-$(ARCH) && \
		GOOS=$(OS) GOARCH=$(ARCH) $(GOBUILD) $(LDFLAGS) \
			-o $(BUILD_DIR)/$(OS)-$(ARCH)/$(BINARY_NAME)$(if $(filter windows,$(OS)),.exe,) \
			$(MAIN_FILE) && \
	) echo "All platforms built successfully!"

## install: Install the binary to $GOPATH/bin
install: build
	@echo "Installing $(BINARY_NAME) to $(GOPATH)/bin..."
	@mkdir -p $(GOPATH)/bin
	@cp $(BINARY_PATH) $(GOPATH)/bin/
	@echo "Installation complete!"

## clean: Remove build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@echo "Clean complete!"

## test: Run all tests
test:
	@echo "Running tests..."
	@$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo "Tests complete!"

## test-coverage: Run tests with coverage report
test-coverage: test
	@echo "Generating coverage report..."
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## lint: Run linter
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

## fmt: Format code
fmt:
	@echo "Formatting code..."
	@$(GOFMT) ./...
	@echo "Formatting complete!"

## vet: Run go vet
vet:
	@echo "Running go vet..."
	@$(GOCMD) vet ./...
	@echo "Vet complete!"

## mod: Download and tidy dependencies
mod:
	@echo "Downloading dependencies..."
	@$(GOMOD) download
	@$(GOMOD) tidy
	@echo "Dependencies updated!"

## run: Build and run the application
run: build
	@echo "Running $(BINARY_NAME)..."
	@./$(BINARY_PATH)

## run-interactive: Build and run in interactive mode
run-interactive: build
	@echo "Running $(BINARY_NAME) in interactive mode..."
	@./$(BINARY_PATH) -i

# Container parameters
CONTAINER_ENGINE ?= podman
CONTAINER_IMAGE ?= annotate-operators
CONTAINER_TAG ?= latest
CONTAINER_REGISTRY ?= quay.io/prega

# Default paths for container run
INDEX_INPUT_DIR ?= ../replacer-operator-index
OUTPUT_DIR ?= ./output

## container-build: Build the container image
container-build:
	@echo "Building container image $(CONTAINER_IMAGE):$(CONTAINER_TAG)..."
	@$(CONTAINER_ENGINE) build \
		--build-arg VERSION=$(VERSION) \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		-t $(CONTAINER_IMAGE):$(CONTAINER_TAG) \
		-f Containerfile .
	@echo "Container image built: $(CONTAINER_IMAGE):$(CONTAINER_TAG)"

## container-build-multi: Build multi-arch container image (amd64 + arm64)
container-build-multi:
	@echo "Building multi-arch container image..."
	@$(CONTAINER_ENGINE) manifest create $(CONTAINER_IMAGE):$(CONTAINER_TAG) || true
	@$(CONTAINER_ENGINE) build \
		--platform linux/amd64,linux/arm64 \
		--build-arg VERSION=$(VERSION) \
		--manifest $(CONTAINER_IMAGE):$(CONTAINER_TAG) \
		-f Containerfile .
	@echo "Multi-arch container image built: $(CONTAINER_IMAGE):$(CONTAINER_TAG)"

## container-run: Run the container with mounted volumes (usage: make container-run OPERATORS="odf-operator metallb-operator")
container-run:
	@echo "Running $(CONTAINER_IMAGE):$(CONTAINER_TAG)..."
	@mkdir -p $(OUTPUT_DIR)
	@$(CONTAINER_ENGINE) run --rm \
		-v $(shell realpath $(INDEX_INPUT_DIR)):/data/input:Z \
		-v $(shell realpath $(OUTPUT_DIR)):/data/output:Z \
		$(CONTAINER_IMAGE):$(CONTAINER_TAG) \
		-f /data/input/index.json $(OPERATORS)

## container-run-interactive: Run the container in interactive mode
container-run-interactive:
	@echo "Running $(CONTAINER_IMAGE):$(CONTAINER_TAG) in interactive mode..."
	@$(CONTAINER_ENGINE) run --rm -it \
		-v $(shell realpath $(INDEX_INPUT_DIR)):/data/input:Z \
		$(CONTAINER_IMAGE):$(CONTAINER_TAG) \
		-i -f /data/input/index.json

## container-push: Push the container image to registry
container-push:
	@echo "Pushing $(CONTAINER_REGISTRY)/$(CONTAINER_IMAGE):$(CONTAINER_TAG)..."
	@$(CONTAINER_ENGINE) tag $(CONTAINER_IMAGE):$(CONTAINER_TAG) $(CONTAINER_REGISTRY)/$(CONTAINER_IMAGE):$(CONTAINER_TAG)
	@$(CONTAINER_ENGINE) push $(CONTAINER_REGISTRY)/$(CONTAINER_IMAGE):$(CONTAINER_TAG)
	@echo "Container image pushed: $(CONTAINER_REGISTRY)/$(CONTAINER_IMAGE):$(CONTAINER_TAG)"

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
	@echo ""
	@echo "Container Variables:"
	@echo "  CONTAINER_ENGINE   Container runtime (default: podman)"
	@echo "  CONTAINER_IMAGE    Image name (default: annotate-operators)"
	@echo "  CONTAINER_TAG      Image tag (default: latest)"
	@echo "  INDEX_INPUT_DIR    Path to index.json directory (default: ../replacer-operator-index)"
	@echo "  OUTPUT_DIR         Output directory (default: ./output)"
	@echo "  OPERATORS          Space-separated list of operators to annotate"
	@echo ""
	@echo "Container Examples:"
	@echo "  make container-build"
	@echo "  make container-run OPERATORS='odf-operator metallb-operator'"
	@echo "  make container-run-interactive"

.DEFAULT_GOAL := help

