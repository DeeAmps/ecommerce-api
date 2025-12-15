# ==================================
# Go E-Commerce Makefile
# Chapter 26: Containerization
# ==================================
# Comprehensive commands for development, testing, and deployment

.PHONY: help build run test clean docker-up docker-down migrate-up migrate-down lint

# Version from git tag or 'dev'
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME ?= $(shell date -u '+%Y-%m-%d_%H:%M:%S')

# Docker settings
DOCKER_REGISTRY ?= your-registry.com
DOCKER_IMAGE_PREFIX ?= go-ecommerce

# ==================================
# Default target
# ==================================
help:
	@echo "🛒 Go E-Commerce - Available Commands"
	@echo "======================================"
	@echo ""
	@echo "Development:"
	@echo "  make run           - Run the application"
	@echo "  make dev           - Run with hot reload (Air)"
	@echo "  make build         - Build the binary"
	@echo "  make test          - Run tests"
	@echo "  make test-cover    - Run tests with coverage"
	@echo "  make lint          - Run linter"
	@echo "  make fmt           - Format code"
	@echo ""
	@echo "Docker (Development):"
	@echo "  make docker-up     - Start all Docker services"
	@echo "  make docker-down   - Stop all Docker services"
	@echo "  make docker-logs   - View Docker logs"
	@echo "  make docker-dev    - Start dev environment with hot reload"
	@echo "  make docker-shell  - Shell into dev container"
	@echo ""
	@echo "Docker (Production):"
	@echo "  make docker-build  - Build production Docker image"
	@echo "  make docker-push   - Push image to registry"
	@echo "  make docker-prod   - Start production environment"
	@echo "  make docker-prod-down - Stop production environment"
	@echo ""
	@echo "Microservices:"
	@echo "  make build-services      - Build all microservice images"
	@echo "  make push-services       - Push all microservice images"
	@echo "  make build-product       - Build product service"
	@echo "  make build-order         - Build order service"
	@echo "  make build-payment       - Build payment service"
	@echo "  make build-notification  - Build notification service"
	@echo ""
	@echo "Database:"
	@echo "  make migrate-up    - Run database migrations"
	@echo "  make migrate-down  - Rollback last migration"
	@echo "  make migrate-create name=<name> - Create new migration"
	@echo "  make migrate-reset - Reset database"
	@echo ""
	@echo "Utilities:"
	@echo "  make clean         - Remove build artifacts"
	@echo "  make deps          - Download dependencies"
	@echo "  make docs          - Generate API documentation"
	@echo "  make security      - Run security scan"

# ==================================
# Development
# ==================================

run:
	@echo "🚀 Starting application..."
	go run cmd/api/main.go

dev:
	@echo "🔥 Starting with hot reload..."
	air -c .air.toml

build:
	@echo "🔨 Building binary..."
	CGO_ENABLED=0 GOOS=linux go build \
		-ldflags="-w -s -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" \
		-o bin/api ./cmd/api

test:
	@echo "🧪 Running tests..."
	go test -v ./...

test-cover:
	@echo "🧪 Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "📊 Coverage report generated: coverage.html"

test-integration:
	@echo "🧪 Running integration tests..."
	go test -v -tags=integration ./tests/integration/...

lint:
	@echo "🔍 Running linter..."
	golangci-lint run ./...

fmt:
	@echo "✨ Formatting code..."
	go fmt ./...
	goimports -w .

deps:
	@echo "📦 Downloading dependencies..."
	go mod download
	go mod tidy

# ==================================
# Docker - Development
# ==================================

docker-up:
	@echo "🐳 Starting Docker services..."
	docker compose up -d

docker-down:
	@echo "🐳 Stopping Docker services..."
	docker compose down

docker-logs:
	docker compose logs -f

docker-rebuild:
	@echo "🐳 Rebuilding Docker services..."
	docker compose up -d --build

docker-dev:
	@echo "🐳 Starting development environment..."
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d

docker-shell:
	@echo "🐳 Opening shell in dev container..."
	docker compose exec api /bin/sh

docker-ps:
	@echo "🐳 Docker container status..."
	docker compose ps

docker-clean:
	@echo "🐳 Cleaning Docker resources..."
	docker compose down -v --remove-orphans
	docker system prune -f

# ==================================
# Docker - Production
# ==================================

docker-build:
	@echo "🐳 Building production image..."
	docker build \
		--target runtime \
		--build-arg VERSION=$(VERSION) \
		-t $(DOCKER_IMAGE_PREFIX)-api:$(VERSION) \
		-t $(DOCKER_IMAGE_PREFIX)-api:latest \
		.

docker-push:
	@echo "🐳 Pushing image to registry..."
	docker tag $(DOCKER_IMAGE_PREFIX)-api:$(VERSION) $(DOCKER_REGISTRY)/$(DOCKER_IMAGE_PREFIX)-api:$(VERSION)
	docker tag $(DOCKER_IMAGE_PREFIX)-api:latest $(DOCKER_REGISTRY)/$(DOCKER_IMAGE_PREFIX)-api:latest
	docker push $(DOCKER_REGISTRY)/$(DOCKER_IMAGE_PREFIX)-api:$(VERSION)
	docker push $(DOCKER_REGISTRY)/$(DOCKER_IMAGE_PREFIX)-api:latest

docker-prod:
	@echo "🐳 Starting production environment..."
	docker compose -f docker-compose.prod.yml up -d

docker-prod-down:
	@echo "🐳 Stopping production environment..."
	docker compose -f docker-compose.prod.yml down

docker-prod-logs:
	docker compose -f docker-compose.prod.yml logs -f

# ==================================
# Microservices Build
# ==================================

build-services: build-product build-order build-payment build-notification
	@echo "✅ All microservices built"

push-services:
	@echo "🐳 Pushing all microservice images..."
	docker push $(DOCKER_REGISTRY)/$(DOCKER_IMAGE_PREFIX)-product:$(VERSION)
	docker push $(DOCKER_REGISTRY)/$(DOCKER_IMAGE_PREFIX)-order:$(VERSION)
	docker push $(DOCKER_REGISTRY)/$(DOCKER_IMAGE_PREFIX)-payment:$(VERSION)
	docker push $(DOCKER_REGISTRY)/$(DOCKER_IMAGE_PREFIX)-notification:$(VERSION)

build-product:
	@echo "🐳 Building product service..."
	docker build \
		-t $(DOCKER_IMAGE_PREFIX)-product:$(VERSION) \
		-t $(DOCKER_IMAGE_PREFIX)-product:latest \
		-f services/product/Dockerfile \
		.

build-order:
	@echo "🐳 Building order service..."
	docker build \
		-t $(DOCKER_IMAGE_PREFIX)-order:$(VERSION) \
		-t $(DOCKER_IMAGE_PREFIX)-order:latest \
		-f services/order/Dockerfile \
		.

build-payment:
	@echo "🐳 Building payment service..."
	docker build \
		-t $(DOCKER_IMAGE_PREFIX)-payment:$(VERSION) \
		-t $(DOCKER_IMAGE_PREFIX)-payment:latest \
		-f services/payment/Dockerfile \
		.

build-notification:
	@echo "🐳 Building notification service..."
	docker build \
		-t $(DOCKER_IMAGE_PREFIX)-notification:$(VERSION) \
		-t $(DOCKER_IMAGE_PREFIX)-notification:latest \
		-f services/notification/Dockerfile \
		.

# ==================================
# Database
# ==================================

migrate-up:
	@echo "📊 Running migrations..."
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" up

migrate-down:
	@echo "📊 Rolling back migration..."
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" down 1

migrate-create:
	@echo "📊 Creating migration: $(name)"
	migrate create -ext sql -dir migrations -seq $(name)

migrate-reset:
	@echo "📊 Resetting database..."
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" drop -f
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" up

migrate-status:
	@echo "📊 Migration status..."
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" version

# ==================================
# Utilities
# ==================================

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html

docs:
	@echo "📚 Generating API documentation..."
	swag init -g cmd/api/main.go -o docs/swagger

security:
	@echo "🔒 Checking for vulnerabilities..."
	govulncheck ./...

proto:
	@echo "📝 Generating protobuf code..."
	protoc --go_out=. --go-grpc_out=. services/shared/proto/*.proto

# ==================================
# Chapter Navigation
# ==================================

chapters:
	@echo "📚 Available Chapters:"
	@git branch -a | grep chapter | sed 's/.*\//  /'

chapter:
	@echo "📖 Switching to chapter $(num)..."
	git checkout chapter-$(num)-*

# ==================================
# CI/CD Helpers
# ==================================

ci-test:
	@echo "🧪 Running CI tests..."
	go test -race -coverprofile=coverage.out -covermode=atomic ./...

ci-build:
	@echo "🔨 CI build..."
	make docker-build
	make build-services

version:
	@echo "Version: $(VERSION)"
	@echo "Build Time: $(BUILD_TIME)"
