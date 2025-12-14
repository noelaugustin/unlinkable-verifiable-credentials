.PHONY: all build test clean lint fmt install-tools proto help

# Variables
BINARY_DIR=bin
ISSUER_BINARY=$(BINARY_DIR)/issuer
VERIFIER_BINARY=$(BINARY_DIR)/verifier
WALLET_BINARY=$(BINARY_DIR)/wallet

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt

all: test build

## Build all binaries
build: build-issuer build-verifier build-wallet

build-issuer:
	@echo "Building issuer..."
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(ISSUER_BINARY) ./cmd/issuer

build-verifier:
	@echo "Building verifier..."
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(VERIFIER_BINARY) ./cmd/verifier

build-wallet:
	@echo "Building wallet..."
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(WALLET_BINARY) ./cmd/wallet

## Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -cover ./...

## Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.txt -covermode=atomic ./...
	$(GOCMD) tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report: coverage.html"

## Run benchmarks
bench:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

## Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BINARY_DIR)
	rm -f coverage.txt coverage.html

## Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...

## Run linter
lint:
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: make install-tools" && exit 1)
	golangci-lint run ./...

## Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

## Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

## Generate protobuf files
proto:
	@echo "Generating protobuf files..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/*.proto

## Run issuer service
run-issuer: build-issuer
	@echo "Starting issuer service..."
	$(ISSUER_BINARY)

## Run verifier service
run-verifier: build-verifier
	@echo "Starting verifier service..."
	$(VERIFIER_BINARY)

## Run wallet CLI
run-wallet: build-wallet
	@echo "Starting wallet..."
	$(WALLET_BINARY)

## Help
help:
	@echo "Available targets:"
	@echo "  make build          - Build all binaries"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage report"
	@echo "  make bench          - Run benchmarks"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Run linter"
	@echo "  make install-tools  - Install development tools"
	@echo "  make deps           - Download dependencies"
	@echo "  make proto          - Generate protobuf files"
	@echo "  make run-issuer     - Run issuer service"
	@echo "  make run-verifier   - Run verifier service"
	@echo "  make run-wallet     - Run wallet CLI"
