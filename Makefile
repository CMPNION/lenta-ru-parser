.PHONY: help build run test clean docker docker-build docker-run docker-compose-up docker-compose-down deploy lint fmt vet install examples

# Variables
BINARY_NAME=parser
GO_VERSION=$(shell go version | awk '{print $$3}')
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
VERSION=1.0.0

# Colors for output
BLUE=\033[0;34m
GREEN=\033[0;32m
YELLOW=\033[0;33m
RED=\033[0;31m
NC=\033[0m # No Color

help: ## Show this help message
	@echo "$(BLUE)Product Parser - Makefile Commands$(NC)"
	@echo ""
	@echo "$(GREEN)Available targets:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(GREEN)Example usage:$(NC)"
	@echo "  make build              # Build the parser binary"
	@echo "  make run               # Run parser with default settings"
	@echo "  make docker-build      # Build Docker image"
	@echo "  make docker-run        # Run parser in Docker"

# =============================================================================
# BUILD TARGETS
# =============================================================================

build: ## Build the parser binary
	@echo "$(BLUE)Building parser...$(NC)"
	go build -o $(BINARY_NAME) \
		-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)" \
		./cmd
	@echo "$(GREEN)✓ Build complete: $(BINARY_NAME)$(NC)"

build-linux: ## Build binary for Linux
	@echo "$(BLUE)Building for Linux...$(NC)"
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux \
		-ldflags "-s -w" \
		./cmd
	@echo "$(GREEN)✓ Linux binary: $(BINARY_NAME)-linux$(NC)"

build-mac: ## Build binary for macOS
	@echo "$(BLUE)Building for macOS...$(NC)"
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_NAME)-mac \
		-ldflags "-s -w" \
		./cmd
	@echo "$(GREEN)✓ macOS binary: $(BINARY_NAME)-mac$(NC)"

build-windows: ## Build binary for Windows
	@echo "$(BLUE)Building for Windows...$(NC)"
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_NAME).exe \
		-ldflags "-s -w" \
		./cmd
	@echo "$(GREEN)✓ Windows binary: $(BINARY_NAME).exe$(NC)"

build-all: build build-linux build-mac build-windows ## Build for all platforms

# =============================================================================
# RUN TARGETS
# =============================================================================

run: build ## Build and run parser with default settings
	@echo "$(BLUE)Running parser...$(NC)"
	./$(BINARY_NAME) -verbose

run-quiet: build ## Build and run parser quietly
	./$(BINARY_NAME) -output ./output

run-proxy: build ## Run parser with proxy (set PROXY env var)
	@echo "$(BLUE)Running with proxy: $(PROXY)$(NC)"
	./$(BINARY_NAME) -proxy $(PROXY) -verbose

run-custom-timeout: build ## Run parser with custom timeout
	@echo "$(BLUE)Running with 60s timeout...$(NC)"
	./$(BINARY_NAME) -timeout 60s -verbose

run-all-options: build ## Run parser with all options
	@echo "$(BLUE)Running with all options...$(NC)"
	./$(BINARY_NAME) \
		-verbose \
		-timeout 45s \
		-retries 5 \
		-output ./results \
		-address "Москва"

# =============================================================================
# TEST TARGETS
# =============================================================================

test: ## Run unit tests
	@echo "$(BLUE)Running tests...$(NC)"
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Tests complete. Coverage: coverage.html$(NC)"

test-short: ## Run tests without race detector
	@echo "$(BLUE)Running tests (short mode)...$(NC)"
	go test -v -short ./...

test-coverage: ## Show test coverage
	@echo "$(BLUE)Generating coverage report...$(NC)"
	go test -cover ./...
	@echo "$(GREEN)✓ Coverage report generated$(NC)"

# =============================================================================
# CODE QUALITY TARGETS
# =============================================================================

fmt: ## Format code
	@echo "$(BLUE)Formatting code...$(NC)"
	go fmt ./...
	@echo "$(GREEN)✓ Code formatted$(NC)"

lint: ## Run linter
	@echo "$(BLUE)Running linter...$(NC)"
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run ./... --timeout=5m
	@echo "$(GREEN)✓ Lint check complete$(NC)"

vet: ## Run go vet
	@echo "$(BLUE)Running go vet...$(NC)"
	go vet ./...
	@echo "$(GREEN)✓ Vet check complete$(NC)"

check: fmt vet lint ## Run all code quality checks

# =============================================================================
# DEPENDENCY TARGETS
# =============================================================================

deps: ## Download dependencies
	@echo "$(BLUE)Downloading dependencies...$(NC)"
	go mod download
	go mod tidy
	@echo "$(GREEN)✓ Dependencies updated$(NC)"

update-deps: ## Update all dependencies
	@echo "$(BLUE)Updating dependencies...$(NC)"
	go get -u ./...
	go mod tidy
	@echo "$(GREEN)✓ Dependencies updated$(NC)"

install: build ## Install binary to GOBIN
	@echo "$(BLUE)Installing parser...$(NC)"
	go install ./cmd
	@echo "$(GREEN)✓ Parser installed$(NC)"

# =============================================================================
# DOCKER TARGETS
# =============================================================================

docker-build: ## Build Docker image
	@echo "$(BLUE)Building Docker image...$(NC)"
	docker build -t parser:$(VERSION) -t parser:latest .
	@echo "$(GREEN)✓ Docker image built: parser:$(VERSION)$(NC)"

docker-run: ## Run parser in Docker
	@echo "$(BLUE)Running parser in Docker...$(NC)"
	docker run -v $$(pwd)/output:/app/output parser:latest -verbose

docker-run-proxy: ## Run parser in Docker with proxy
	@echo "$(BLUE)Running Docker with proxy...$(NC)"
	docker run -v $$(pwd)/output:/app/output parser:latest -proxy $(PROXY) -verbose

docker-shell: ## Open shell in Docker container
	@echo "$(BLUE)Opening Docker shell...$(NC)"
	docker run -it -v $$(pwd)/output:/app/output parser:latest sh

docker-compose-up: ## Start Docker Compose services
	@echo "$(BLUE)Starting Docker Compose...$(NC)"
	docker-compose up -d
	@echo "$(GREEN)✓ Services started$(NC)"
	@echo "View logs with: make docker-compose-logs"

docker-compose-down: ## Stop Docker Compose services
	@echo "$(BLUE)Stopping Docker Compose...$(NC)"
	docker-compose down
	@echo "$(GREEN)✓ Services stopped$(NC)"

docker-compose-logs: ## View Docker Compose logs
	docker-compose logs -f parser

docker-compose-restart: ## Restart Docker Compose services
	@echo "$(BLUE)Restarting Docker Compose...$(NC)"
	docker-compose restart
	@echo "$(GREEN)✓ Services restarted$(NC)"

docker-clean: ## Remove Docker images and containers
	@echo "$(YELLOW)Removing Docker resources...$(NC)"
	docker-compose down -v
	docker rmi parser:latest parser:$(VERSION) 2>/dev/null || true
	@echo "$(GREEN)✓ Docker resources cleaned$(NC)"

# =============================================================================
# DEPLOYMENT TARGETS
# =============================================================================

deploy-docker: docker-build docker-run ## Build and run Docker image

deploy-systemd: build ## Create systemd service file
	@echo "$(BLUE)Creating systemd service...$(NC)"
	@echo "Requires root: sudo make deploy-systemd"
	@echo "See DEPLOYMENT.md for detailed instructions"

deploy-k8s: docker-build ## Prepare for Kubernetes deployment
	@echo "$(BLUE)Kubernetes deployment preparation...$(NC)"
	@echo "Next steps:"
	@echo "  1. Push image: docker push myregistry/parser:$(VERSION)"
	@echo "  2. Apply manifests: kubectl apply -f k8s/"
	@echo "  3. Check status: kubectl get pods"
	@echo "See DEPLOYMENT.md for detailed instructions"

# =============================================================================
# DEVELOPMENT TARGETS
# =============================================================================

dev: deps build run ## Complete development setup and run

dev-watch: ## Watch and rebuild on changes (requires entr)
	@which entr > /dev/null || (echo "entr not found. Install with: brew install entr"; exit 1)
	@echo "$(BLUE)Watching for changes...$(NC)"
	find . -name "*.go" | entr -r make run

examples: build ## Run usage examples
	@echo "$(BLUE)Running examples...$(NC)"
	@echo "Example 1: Basic run"
	./$(BINARY_NAME) -output ./output/example1 -verbose
	@echo ""
	@echo "Example 2: Custom timeout"
	./$(BINARY_NAME) -output ./output/example2 -timeout 45s -verbose
	@echo ""
	@echo "$(GREEN)✓ Examples complete. Check ./output/example*/$(NC)"

info: ## Show build information
	@echo "$(BLUE)Build Information$(NC)"
	@echo "  Binary:     $(BINARY_NAME)"
	@echo "  Version:    $(VERSION)"
	@echo "  Go:         $(GO_VERSION)"
	@echo "  Commit:     $(GIT_COMMIT)"
	@echo "  Build Time: $(BUILD_TIME)"

# =============================================================================
# CLEANUP TARGETS
# =============================================================================

clean: ## Remove build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	rm -f $(BINARY_NAME) $(BINARY_NAME)-* *.exe coverage.out coverage.html
	@echo "$(GREEN)✓ Clean complete$(NC)"

clean-output: ## Remove output directory
	@echo "$(YELLOW)Removing output directory...$(NC)"
	rm -rf output/
	@echo "$(GREEN)✓ Output directory removed$(NC)"

clean-all: clean clean-output docker-clean ## Remove all artifacts and Docker resources
	@echo "$(GREEN)✓ Complete cleanup done$(NC)"

# =============================================================================
# DOCUMENTATION TARGETS
# =============================================================================

docs: ## Display documentation
	@echo "$(BLUE)Documentation Files:$(NC)"
	@echo "  README.md       - User guide and features"
	@echo "  QUICKSTART.md   - 5-minute quick start"
	@echo "  DEPLOYMENT.md   - Deployment strategies"
	@echo "  ARCHITECTURE.md - Technical design and architecture"
	@echo ""
	@echo "$(GREEN)View with:$(NC)"
	@echo "  cat README.md"
	@echo "  cat QUICKSTART.md"
	@echo "  cat DEPLOYMENT.md"

# =============================================================================
# UTILITY TARGETS
# =============================================================================

version: ## Show version information
	@echo "$(BLUE)Parser Version Information$(NC)"
	@echo "  Version: $(VERSION)"
	@echo "  Build:   $(BUILD_TIME)"
	@echo "  Commit:  $(GIT_COMMIT)"

status: ## Show project status
	@echo "$(BLUE)Project Status$(NC)"
	@echo "  Go version:  $(GO_VERSION)"
	@echo "  Git status:"
	@git status --short || echo "  (not a git repo)"
	@echo "  Go modules:"
	@go mod graph | wc -l && echo "  dependencies installed"

# Default target
.DEFAULT_GOAL := help
