# Go E-Commerce Makefile
# =====================
# This Makefile provides convenient commands for development

.PHONY: help build run test clean docker-up docker-down migrate-up migrate-down lint

# Default target
help:
	@echo "🛒 Go E-Commerce - Available Commands"
	@echo "======================================"
	@echo ""
	@echo "Development:"
	@echo "  make run          - Run the application"
	@echo "  make build        - Build the binary"
	@echo "  make test         - Run tests"
	@echo "  make test-cover   - Run tests with coverage"
	@echo "  make lint         - Run linter"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-up    - Start all Docker services"
	@echo "  make docker-down  - Stop all Docker services"
	@echo "  make docker-logs  - View Docker logs"
	@echo ""
	@echo "Database:"
	@echo "  make migrate-up   - Run database migrations"
	@echo "  make migrate-down - Rollback last migration"
	@echo "  make migrate-create name=<name> - Create new migration"
	@echo ""
	@echo "Utilities:"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make deps         - Download dependencies"
	@echo "  make docs         - Generate API documentation"

# ==================
# Development
# ==================

# Run the application
run:
	@echo "🚀 Starting application..."
	go run cmd/api/main.go

# Build the binary
build:
	@echo "🔨 Building binary..."
	CGO_ENABLED=0 GOOS=linux go build -o bin/api cmd/api/main.go

# Run tests
test:
	@echo "🧪 Running tests..."
	go test -v ./...

# Run tests with coverage
test-cover:
	@echo "🧪 Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "📊 Coverage report generated: coverage.html"

# Run linter
lint:
	@echo "🔍 Running linter..."
	golangci-lint run ./...

# Download dependencies
deps:
	@echo "📦 Downloading dependencies..."
	go mod download
	go mod tidy

# ==================
# Docker
# ==================

# Start Docker services
docker-up:
	@echo "🐳 Starting Docker services..."
	docker-compose up -d

# Stop Docker services
docker-down:
	@echo "🐳 Stopping Docker services..."
	docker-compose down

# View Docker logs
docker-logs:
	docker-compose logs -f

# Rebuild and start Docker services
docker-rebuild:
	@echo "🐳 Rebuilding Docker services..."
	docker-compose up -d --build

# ==================
# Database
# ==================

# Run migrations up
migrate-up:
	@echo "📊 Running migrations..."
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" up

# Run migrations down
migrate-down:
	@echo "📊 Rolling back migration..."
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" down 1

# Create new migration
migrate-create:
	@echo "📊 Creating migration: $(name)"
	migrate create -ext sql -dir migrations -seq $(name)

# Reset database (down all, then up all)
migrate-reset:
	@echo "📊 Resetting database..."
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" drop -f
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" up

# ==================
# Utilities
# ==================

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Generate API documentation
docs:
	@echo "📚 Generating API documentation..."
	swag init -g cmd/api/main.go -o docs/swagger

# Format code
fmt:
	@echo "✨ Formatting code..."
	go fmt ./...

# Check for security vulnerabilities
security:
	@echo "🔒 Checking for vulnerabilities..."
	govulncheck ./...

# Run the application with hot reload (requires air)
dev:
	@echo "🔥 Starting with hot reload..."
	air

# ==================
# Chapter Navigation
# ==================

# List all chapter branches
chapters:
	@echo "📚 Available Chapters:"
	@git branch -a | grep chapter | sed 's/.*\//  /'

# Switch to a specific chapter
chapter:
	@echo "📖 Switching to chapter $(num)..."
	git checkout chapter-$(num)-*

