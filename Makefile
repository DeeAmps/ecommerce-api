# ==================================
# Go E-Commerce Makefile
# Chapter 28: CI/CD with GitHub Actions
# ==================================
# Comprehensive commands for development, testing, and deployment

.PHONY: help build run test clean docker-up docker-down migrate-up migrate-down lint k8s-apply k8s-delete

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
	@echo "Kubernetes:"
	@echo "  make k8s-apply-dev       - Deploy to development cluster"
	@echo "  make k8s-apply-prod      - Deploy to production cluster"
	@echo "  make k8s-delete-dev      - Delete development deployment"
	@echo "  make k8s-delete-prod     - Delete production deployment"
	@echo "  make k8s-status          - Show deployment status"
	@echo "  make k8s-logs            - View pod logs"
	@echo "  make k8s-port-forward    - Port forward API service"
	@echo "  make k8s-rollback        - Rollback deployment"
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

# ==================================
# Kubernetes Deployment
# ==================================

KUBE_CONTEXT ?= $(shell kubectl config current-context)

k8s-context:
	@echo "☸️  Current Kubernetes context: $(KUBE_CONTEXT)"

k8s-apply-dev:
	@echo "☸️  Deploying to development..."
	kubectl apply -k deployments/kubernetes/overlays/development

k8s-apply-prod:
	@echo "☸️  Deploying to production..."
	@read -p "Are you sure you want to deploy to production? [y/N] " confirm && [ "$$confirm" = "y" ]
	kubectl apply -k deployments/kubernetes/overlays/production

k8s-delete-dev:
	@echo "☸️  Deleting development deployment..."
	kubectl delete -k deployments/kubernetes/overlays/development

k8s-delete-prod:
	@echo "☸️  Deleting production deployment..."
	@read -p "Are you sure you want to delete production? [y/N] " confirm && [ "$$confirm" = "y" ]
	kubectl delete -k deployments/kubernetes/overlays/production

k8s-status:
	@echo "☸️  Deployment status..."
	kubectl get all -n ecommerce

k8s-status-dev:
	@echo "☸️  Development deployment status..."
	kubectl get all -n ecommerce-dev

k8s-pods:
	@echo "☸️  Pod status..."
	kubectl get pods -n ecommerce -o wide

k8s-logs:
	@echo "☸️  Viewing logs for $(pod)..."
	kubectl logs -f -n ecommerce $(pod)

k8s-logs-api:
	@echo "☸️  Viewing API logs..."
	kubectl logs -f -n ecommerce -l app.kubernetes.io/name=api

k8s-logs-all:
	@echo "☸️  Viewing all service logs..."
	kubectl logs -f -n ecommerce -l app.kubernetes.io/part-of=ecommerce --max-log-requests=10

k8s-port-forward:
	@echo "☸️  Port forwarding API to localhost:8080..."
	kubectl port-forward -n ecommerce svc/api-service 8080:8080

k8s-port-forward-grafana:
	@echo "☸️  Port forwarding Grafana to localhost:3000..."
	kubectl port-forward -n ecommerce svc/grafana 3000:3000

k8s-rollback:
	@echo "☸️  Rolling back $(deployment)..."
	kubectl rollout undo -n ecommerce deployment/$(deployment)

k8s-rollback-api:
	@echo "☸️  Rolling back API deployment..."
	kubectl rollout undo -n ecommerce deployment/api

k8s-restart:
	@echo "☸️  Restarting $(deployment)..."
	kubectl rollout restart -n ecommerce deployment/$(deployment)

k8s-restart-all:
	@echo "☸️  Restarting all deployments..."
	kubectl rollout restart -n ecommerce deployment/api
	kubectl rollout restart -n ecommerce deployment/product-service
	kubectl rollout restart -n ecommerce deployment/order-service
	kubectl rollout restart -n ecommerce deployment/payment-service
	kubectl rollout restart -n ecommerce deployment/notification-service

k8s-scale:
	@echo "☸️  Scaling $(deployment) to $(replicas) replicas..."
	kubectl scale -n ecommerce deployment/$(deployment) --replicas=$(replicas)

k8s-describe:
	@echo "☸️  Describing $(resource)..."
	kubectl describe -n ecommerce $(resource)

k8s-events:
	@echo "☸️  Recent events..."
	kubectl get events -n ecommerce --sort-by='.lastTimestamp' | tail -20

k8s-exec:
	@echo "☸️  Executing shell in $(pod)..."
	kubectl exec -it -n ecommerce $(pod) -- /bin/sh

k8s-top:
	@echo "☸️  Resource usage..."
	kubectl top pods -n ecommerce

k8s-hpa:
	@echo "☸️  HPA status..."
	kubectl get hpa -n ecommerce

k8s-secrets:
	@echo "☸️  Secrets (names only)..."
	kubectl get secrets -n ecommerce

k8s-configmaps:
	@echo "☸️  ConfigMaps..."
	kubectl get configmaps -n ecommerce

k8s-dry-run-dev:
	@echo "☸️  Dry run (development)..."
	kubectl apply -k deployments/kubernetes/overlays/development --dry-run=client

k8s-dry-run-prod:
	@echo "☸️  Dry run (production)..."
	kubectl apply -k deployments/kubernetes/overlays/production --dry-run=client

k8s-diff-dev:
	@echo "☸️  Diff (development)..."
	kubectl diff -k deployments/kubernetes/overlays/development || true

k8s-diff-prod:
	@echo "☸️  Diff (production)..."
	kubectl diff -k deployments/kubernetes/overlays/production || true

k8s-validate:
	@echo "☸️  Validating manifests..."
	kubectl apply -k deployments/kubernetes/base --dry-run=server --validate=true
