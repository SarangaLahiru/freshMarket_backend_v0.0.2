# FreshMarket Backend Makefile

# Variables
APP_NAME = freshmarket-api
BINARY_NAME = main
BUILD_DIR = build
DOCKER_IMAGE = freshmarket-api
DOCKER_TAG = latest
GO_VERSION = 1.24

# Colors for output
RED = \033[0;31m
GREEN = \033[0;32m
YELLOW = \033[1;33m
BLUE = \033[0;34m
NC = \033[0m # No Color

# Default target
.DEFAULT_GOAL := help

##@ General
.PHONY: help
help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development
.PHONY: run
run: ## Run the application locally
	@echo "$(BLUE)Running application...$(NC)"
	@go run cmd/api/main.go

.PHONY: dev
dev: ## Run the application in development mode with auto-reload
	@echo "$(BLUE)Starting development server with auto-reload...$(NC)"
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "$(YELLOW)Air not installed. Install with: go install github.com/cosmtrek/air@latest$(NC)"; \
		make run; \
	fi

.PHONY: build
build: ## Build the application
	@echo "$(BLUE)Building application...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/api/main.go
	@echo "$(GREEN)Build completed: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

.PHONY: clean
clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	@rm -rf $(BUILD_DIR)
	@go clean
	@echo "$(GREEN)Clean completed$(NC)"

##@ Code Quality
.PHONY: fmt
fmt: ## Format Go code
	@echo "$(BLUE)Formatting code...$(NC)"
	@go fmt ./...
	@echo "$(GREEN)Code formatted$(NC)"

.PHONY: lint
lint: ## Run linter
	@echo "$(BLUE)Running linter...$(NC)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "$(YELLOW)golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest$(NC)"; \
		echo "$(BLUE)Running go vet instead...$(NC)"; \
		go vet ./...; \
	fi

.PHONY: vet
vet: ## Run go vet
	@echo "$(BLUE)Running go vet...$(NC)"
	@go vet ./...

.PHONY: mod-tidy
mod-tidy: ## Tidy go modules
	@echo "$(BLUE)Tidying go modules...$(NC)"
	@go mod tidy
	@echo "$(GREEN)Modules tidied$(NC)"

.PHONY: mod-download
mod-download: ## Download go modules
	@echo "$(BLUE)Downloading go modules...$(NC)"
	@go mod download
	@echo "$(GREEN)Modules downloaded$(NC)"

##@ Testing
.PHONY: test
test: ## Run tests
	@echo "$(BLUE)Running tests...$(NC)"
	@go test -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	@echo "$(BLUE)Running tests with coverage...$(NC)"
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(NC)"

.PHONY: test-race
test-race: ## Run tests with race detection
	@echo "$(BLUE)Running tests with race detection...$(NC)"
	@go test -race ./...

.PHONY: benchmark
benchmark: ## Run benchmarks
	@echo "$(BLUE)Running benchmarks...$(NC)"
	@go test -bench=. ./...

##@ Database
.PHONY: db-migrate
db-migrate: ## Run database migrations
	@echo "$(BLUE)Running database migrations...$(NC)"
	@go run cmd/api/main.go --migrate-only

.PHONY: db-seed
db-seed: ## Seed database with sample data
	@echo "$(BLUE)Seeding database...$(NC)"
	@go run cmd/api/main.go --seed-only

.PHONY: db-reset
db-reset: ## Reset database (WARNING: This will delete all data)
	@echo "$(RED)WARNING: This will delete all data in the database$(NC)"
	@read -p "Are you sure? (y/N): " confirm && [ "$$confirm" = "y" ]
	@echo "$(BLUE)Resetting database...$(NC)"
	@# Add your database reset commands here

##@ Docker
.PHONY: docker-build
docker-build: ## Build Docker image
	@echo "$(BLUE)Building Docker image...$(NC)"
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "$(GREEN)Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)$(NC)"

.PHONY: docker-run
docker-run: ## Run Docker container
	@echo "$(BLUE)Running Docker container...$(NC)"
	@docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: docker-stop
docker-stop: ## Stop Docker container
	@echo "$(BLUE)Stopping Docker container...$(NC)"
	@docker stop $(APP_NAME) || true

.PHONY: docker-rm
docker-rm: ## Remove Docker container
	@echo "$(BLUE)Removing Docker container...$(NC)"
	@docker rm $(APP_NAME) || true

.PHONY: docker-clean
docker-clean: ## Clean Docker images and containers
	@echo "$(BLUE)Cleaning Docker artifacts...$(NC)"
	@docker stop $(APP_NAME) || true
	@docker rm $(APP_NAME) || true
	@docker rmi $(DOCKER_IMAGE):$(DOCKER_TAG) || true

##@ Docker Compose
.PHONY: compose-up
compose-up: ## Start services with docker-compose
	@echo "$(BLUE)Starting services with docker-compose...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)Services started$(NC)"

.PHONY: compose-down
compose-down: ## Stop services with docker-compose
	@echo "$(BLUE)Stopping services with docker-compose...$(NC)"
	@docker-compose down
	@echo "$(GREEN)Services stopped$(NC)"

.PHONY: compose-logs
compose-logs: ## View docker-compose logs
	@echo "$(BLUE)Viewing docker-compose logs...$(NC)"
	@docker-compose logs -f

.PHONY: compose-build
compose-build: ## Build services with docker-compose
	@echo "$(BLUE)Building services with docker-compose...$(NC)"
	@docker-compose build
	@echo "$(GREEN)Services built$(NC)"

.PHONY: compose-restart
compose-restart: ## Restart services with docker-compose
	@echo "$(BLUE)Restarting services with docker-compose...$(NC)"
	@docker-compose restart
	@echo "$(GREEN)Services restarted$(NC)"

##@ Production
.PHONY: prod-build
prod-build: ## Build production binary
	@echo "$(BLUE)Building production binary...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-w -s' -o $(BUILD_DIR)/$(BINARY_NAME) cmd/api/main.go
	@echo "$(GREEN)Production build completed: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

.PHONY: prod-docker-build
prod-docker-build: ## Build production Docker image
	@echo "$(BLUE)Building production Docker image...$(NC)"
	@docker build -f Dockerfile.prod -t $(DOCKER_IMAGE):prod .
	@echo "$(GREEN)Production Docker image built$(NC)"

##@ Utilities
.PHONY: install-tools
install-tools: ## Install development tools
	@echo "$(BLUE)Installing development tools...$(NC)"
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "$(GREEN)Development tools installed$(NC)"

.PHONY: check-deps
check-deps: ## Check for outdated dependencies
	@echo "$(BLUE)Checking for outdated dependencies...$(NC)"
	@go list -u -m all

.PHONY: update-deps
update-deps: ## Update dependencies
	@echo "$(BLUE)Updating dependencies...$(NC)"
	@go get -u ./...
	@go mod tidy
	@echo "$(GREEN)Dependencies updated$(NC)"

.PHONY: version
version: ## Show version information
	@echo "$(BLUE)Version Information:$(NC)"
	@echo "Go version: $(shell go version)"
	@echo "Git commit: $(shell git rev-parse --short HEAD 2>/dev/null || echo 'unknown')"
	@echo "Build time: $(shell date)"

##@ Security
.PHONY: security-scan
security-scan: ## Run security scan
	@echo "$(BLUE)Running security scan...$(NC)"
	@if command -v gosec > /dev/null; then \
		gosec ./...; \
	else \
		echo "$(YELLOW)gosec not installed. Install with: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest$(NC)"; \
	fi

.PHONY: audit
audit: ## Run security audit
	@echo "$(BLUE)Running security audit...$(NC)"
	@go list -json -deps ./... | nancy sleuth

##@ Documentation
.PHONY: docs
docs: ## Generate documentation
	@echo "$(BLUE)Generating documentation...$(NC)"
	@go doc -all ./... > docs.txt
	@echo "$(GREEN)Documentation generated: docs.txt$(NC)"

.PHONY: swagger
swagger: ## Generate Swagger documentation
	@echo "$(BLUE)Generating Swagger documentation...$(NC)"
	@if command -v swag > /dev/null; then \
		swag init -g cmd/api/main.go; \
	else \
		echo "$(YELLOW)swag not installed. Install with: go install github.com/swaggo/swag/cmd/swag@latest$(NC)"; \
	fi

##@ All-in-one
.PHONY: setup
setup: mod-download install-tools ## Setup development environment
	@echo "$(GREEN)Development environment setup completed$(NC)"

.PHONY: ci
ci: fmt lint test ## Run CI pipeline
	@echo "$(GREEN)CI pipeline completed$(NC)"

.PHONY: pre-commit
pre-commit: fmt lint test ## Run pre-commit checks
	@echo "$(GREEN)Pre-commit checks completed$(NC)"
