.PHONY: help build test run docker-up docker-down migrate clean

help: ## Display this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

build: ## Build the API binary
	@echo "Building API server..."
	@go build -o bin/api cmd/api/main.go
	@echo "Build complete!"

test: ## Run all tests
	@echo "Running tests..."
	@go test -v ./...

run: ## Run the API server
	@echo "Starting API server..."
	@go run cmd/api/main.go

docker-up: ## Start PostgreSQL with docker-compose
	@echo "Starting PostgreSQL..."
	@docker-compose up -d
	@echo "Waiting for PostgreSQL to be ready..."
	@sleep 3
	@echo "PostgreSQL is ready!"

docker-down: ## Stop docker-compose services
	@echo "Stopping services..."
	@docker-compose down

migrate: ## Run database migrations
	@echo "Running migrations..."
	@docker exec -i company_postgres psql -U postgres -d company_db < migrations/001_create_tables.sql
	@echo "Migrations complete!"

clean: ## Remove build artifacts
	@echo "Cleaning up..."
	@rm -rf bin/
	@echo "Clean complete!"

setup: docker-up migrate ## Setup local development environment
	@echo "Development environment ready!"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@echo "Dependencies downloaded!"

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Format complete!"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t company-service:latest .
	@echo "Docker build complete!"
