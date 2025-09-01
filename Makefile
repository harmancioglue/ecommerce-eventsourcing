# Event Sourcing + CQRS E-Commerce Makefile

.PHONY: help build run test test-unit test-integration test-coverage clean deps lint

# Default target
help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

# Build
build: ## Build the application
	@echo "🔨 Building application..."
	@go build -o bin/api cmd/api/main.go
	@echo "✅ Build complete"

# Run
run: ## Run the application
	@echo "🚀 Starting server..."
	@go run cmd/api/main.go

# Dependencies
deps: ## Download and tidy dependencies
	@echo "📦 Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Dependencies updated"

# Testing
test: ## Run all tests
	@echo "🧪 Running all tests..."
	@go test -v ./test/...
	@echo "✅ All tests passed"

test-unit: ## Run unit tests only
	@echo "🔬 Running unit tests..."
	@go test -v ./test/unit/...
	@echo "✅ Unit tests passed"

test-integration: ## Run integration tests only
	@echo "🔗 Running integration tests..."
	@go test -v ./test/integration/...
	@echo "✅ Integration tests passed"

test-coverage: ## Run tests with coverage
	@echo "📊 Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./test/...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"

test-race: ## Run tests with race detection
	@echo "🏃 Running tests with race detection..."
	@go test -v -race ./test/...
	@echo "✅ Race detection tests passed"

# Benchmarks
bench: ## Run benchmarks
	@echo "⚡ Running benchmarks..."
	@go test -bench=. -benchmem ./test/...

# Code Quality
lint: ## Run linter
	@echo "🔍 Running linter..."
	@golangci-lint run ./...
	@echo "✅ Lint passed"

fmt: ## Format code
	@echo "💅 Formatting code..."
	@go fmt ./...
	@echo "✅ Code formatted"

vet: ## Run go vet
	@echo "🔎 Running go vet..."
	@go vet ./...
	@echo "✅ Vet passed"

# Development
dev: deps fmt vet test-unit ## Full development cycle (deps, fmt, vet, unit tests)
	@echo "✅ Development cycle complete"

ci: deps fmt vet lint test ## Full CI pipeline
	@echo "✅ CI pipeline complete"

# Docker
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	@docker build -t ecommerce-eventsourcing:latest .
	@echo "✅ Docker image built"

docker-run: docker-build ## Run in Docker
	@echo "🚀 Running in Docker..."
	@docker run -p 8080:8080 ecommerce-eventsourcing:latest

# Clean
clean: ## Clean build artifacts
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "✅ Clean complete"

# Database migration targets
migrate-up: build-migrate ## Run database migrations
	@echo "⬆️  Running database migrations..."
	@./bin/migrate -action=up

migrate-down: build-migrate ## Rollback database migrations  
	@echo "⬇️  Rolling back database migrations..."
	@./bin/migrate -action=down

migrate-status: build-migrate ## Check migration status
	@echo "📋 Checking migration status..."
	@./bin/migrate -action=status

build-migrate: ## Build migration tool
	@echo "🔨 Building migration tool..."
	@go build -o bin/migrate cmd/migrate/main.go

setup-dev-db: ## Setup development database
	@echo "🗄️  Setting up development database..."
	@./scripts/setup-dev-db.sh

run-dev: build ## Run in development mode (in-memory)
	@echo "🚀 Running application in development mode..."
	@ENVIRONMENT=development ./bin/api

run-prod: build ## Run in production mode (PostgreSQL)
	@echo "🚀 Running application in production mode..."
	@ENVIRONMENT=production ./bin/api

# Database containers (Docker)  
db-up: ## Start database containers
	@echo "🗄️ Starting database..."
	@docker-compose -f deployments/docker/docker-compose.yml up -d postgres redis
	@echo "✅ Database started"

db-down: ## Stop database containers
	@echo "🛑 Stopping database..."
	@docker-compose -f deployments/docker/docker-compose.yml down
	@echo "✅ Database stopped"

# API Testing
api-test: ## Test API with curl
	@echo "📡 Testing API endpoints..."
	@echo "Health check:"
	@curl -s http://localhost:8080/health | jq .
	@echo "\nAdding product to cart:"
	@curl -s -X POST http://localhost:8080/api/v1/cart/add-product \
		-H "Content-Type: application/json" \
		-d '{"customer_id":"test-123","product_id":"prod-456","product_name":"Test Product","quantity":1,"price":99.99}' | jq .
	@echo "\nGetting cart:"
	@curl -s http://localhost:8080/api/v1/cart/test-123 | jq .

# Performance Testing
load-test: ## Run load tests (requires hey command)
	@echo "⚡ Running load tests..."
	@echo "Testing add product endpoint..."
	@hey -n 1000 -c 10 -m POST -H "Content-Type: application/json" \
		-d '{"customer_id":"load-test","product_id":"prod-1","product_name":"Load Test Product","quantity":1,"price":10.0}' \
		http://localhost:8080/api/v1/cart/add-product

# Documentation
docs: ## Generate documentation
	@echo "📚 Generating documentation..."
	@godoc -http=:6060 &
	@echo "✅ Documentation server running on http://localhost:6060"

# Version
version: ## Show version info
	@echo "📋 Version Information:"
	@echo "Go version: $$(go version)"
	@echo "Git commit: $$(git rev-parse --short HEAD)"
	@echo "Build date: $$(date)"

# Quick setup for new developers
setup: deps ## Setup development environment
	@echo "🛠️ Setting up development environment..."
	@go mod tidy
	@go install -a std
	@echo "✅ Development environment ready"
	@echo "💡 Run 'make run' to start the server"
	@echo "💡 Run 'make test' to run all tests"
