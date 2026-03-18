.PHONY: build test clean install run fmt lint vet

# Binary name
BINARY_NAME=gitwise
# Build directory
BUILD_DIR=bin
# Main package path
MAIN_PATH=cmd/gitwise/main.go

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOLINT=golangci-lint

build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

test: ## Run tests
	@echo "Running tests..."
	$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

clean: ## Clean build artifacts
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

install: ## Install binary globally
	@echo "Installing $(BINARY_NAME)..."
	$(GOCMD) install $(MAIN_PATH)

run: build ## Build and run
	@echo "Running $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

fmt: ## Format code
	@echo "Formatting code..."
	$(GOFMT) -s -w .

lint: ## Run linter
	@echo "Running linter..."
	$(GOLINT) run ./...

vet: ## Run go vet
	@echo "Running go vet..."
	$(GOCMD) vet ./...

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Development helpers
dev-explain: ## Test explain command
	$(BUILD_DIR)/$(BINARY_NAME) explain HEAD~1..HEAD

dev-risk: ## Test risk command
	$(BUILD_DIR)/$(BINARY_NAME) risk

dev-trace: ## Test trace command
	$(BUILD_DIR)/$(BINARY_NAME) trace main

dev-why: ## Test why command
	$(BUILD_DIR)/$(BINARY_NAME) why cmd/gitwise/main.go:1

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
