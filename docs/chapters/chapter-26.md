# Chapter 26: Containerization with Docker

> **Branch:** `chapter-26-docker-containerization`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Understand Docker containerization fundamentals
- Build optimized Docker images using multi-stage builds
- Create production-ready Docker configurations
- Set up development environments with hot reload
- Orchestrate multiple services with Docker Compose
- Implement container security best practices

---

## 📚 Prerequisites

- Completed Chapters 1-25
- Docker and Docker Compose installed
- Basic understanding of containerization concepts

---

## 🐳 Docker Overview

### Why Containerization?

| Traditional Deployment | Container Deployment |
|----------------------|---------------------|
| "Works on my machine" | Consistent environments |
| Manual dependency management | Dependencies bundled |
| Environment conflicts | Isolated containers |
| Slow deployments | Fast, reproducible deployments |
| Resource overhead | Efficient resource usage |

### Docker Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      Docker Host                             │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │                   Docker Engine                        │  │
│  └──────────────────────────────────────────────────────┘  │
│                           │                                  │
│     ┌─────────────────────┼─────────────────────┐          │
│     │                     │                      │          │
│     ▼                     ▼                      ▼          │
│  ┌────────┐          ┌────────┐          ┌────────┐        │
│  │  API   │          │ Redis  │          │Postgres│        │
│  │Container│          │Container│          │Container│       │
│  └────────┘          └────────┘          └────────┘        │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │                    Network                             │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │                    Volumes                             │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 Multi-Stage Dockerfile

### Understanding Multi-Stage Builds

Multi-stage builds allow you to:
1. Use different base images for building and running
2. Keep final images small (no build tools included)
3. Separate build-time and runtime dependencies

### Production Dockerfile

```dockerfile
# Stage 1: Build
FROM golang:1.21-alpine AS builder

# Install required packages
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy go mod files first (for caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
# CGO_ENABLED=0 creates a statically linked binary
# -ldflags="-w -s" strips debug information
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/api \
    ./cmd/api

# Stage 2: Runtime
FROM alpine:3.19 AS runtime

RUN apk add --no-cache ca-certificates tzdata

# Create non-root user for security
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/api .
COPY --from=builder /app/migrations ./migrations

# Set ownership
RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/health || exit 1

ENTRYPOINT ["/app/api"]
```

### Build Arguments and Layer Caching

```dockerfile
# Good: Dependencies cached separately
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Bad: No caching
COPY . .
RUN go mod download
```

### Image Size Comparison

| Image Type | Size |
|------------|------|
| golang:1.21 | ~800MB |
| golang:1.21-alpine | ~300MB |
| Final (alpine runtime) | ~20MB |
| Final (scratch) | ~10MB |

---

## 📖 Development Dockerfile

### Hot Reload with Air

```dockerfile
FROM golang:1.21-alpine

# Install development tools
RUN apk add --no-cache git make curl bash

# Install Air for hot reload
RUN go install github.com/cosmtrek/air@latest

# Install other tools
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
RUN go install github.com/go-delve/delve/cmd/dlv@latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8080 2345

CMD ["air", "-c", ".air.toml"]
```

### Air Configuration (.air.toml)

```toml
root = "."
tmp_dir = "tmp"

[build]
  bin = "./tmp/main"
  cmd = "go build -o ./tmp/main ./cmd/api"
  delay = 1000
  include_ext = ["go", "tpl", "tmpl", "html", "yaml", "yml"]
  exclude_dir = ["assets", "tmp", "vendor", "docs"]
  exclude_regex = ["_test.go"]

[color]
  build = "yellow"
  main = "magenta"
  runner = "green"
  watcher = "cyan"

[screen]
  clear_on_rebuild = true
```

---

## 📖 Docker Compose Development

### Development Environment

```yaml
version: '3.8'

services:
  # PostgreSQL Database
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: ecommerce
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5

  # Redis Cache
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    command: redis-server --appendonly yes
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 5s
      retries: 5

  # Application (Development)
  api:
    build:
      context: .
      dockerfile: Dockerfile.dev
    ports:
      - "8080:8080"
      - "2345:2345"  # Debugger
    volumes:
      - .:/app
      - go_modules:/go/pkg/mod
    environment:
      APP_ENV: development
      DB_HOST: postgres
      REDIS_URL: redis://redis:6379
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy

volumes:
  postgres_data:
  go_modules:
```

---

## 📖 Docker Compose Production

### Production Configuration

```yaml
version: '3.8'

services:
  api:
    build:
      context: .
      dockerfile: Dockerfile
      target: runtime
    restart: unless-stopped
    environment:
      APP_ENV: production
      DB_HOST: postgres
      DB_PASSWORD: ${DB_PASSWORD}
      JWT_SECRET: ${JWT_SECRET}
    ports:
      - "8080:8080"
    deploy:
      resources:
        limits:
          cpus: '2'
          memory: 512M
    healthcheck:
      test: ["CMD", "wget", "--spider", "http://localhost:8080/api/v1/health"]
      interval: 30s
      timeout: 10s
      retries: 3
    security_opt:
      - no-new-privileges:true
    read_only: true
    tmpfs:
      - /tmp
```

### Security Settings

| Setting | Purpose |
|---------|---------|
| `security_opt: no-new-privileges` | Prevents privilege escalation |
| `read_only: true` | Read-only filesystem |
| `tmpfs: /tmp` | Writable temp directory |
| `user: appuser` | Non-root user |

---

## 📖 Microservices Dockerization

### Service Dockerfile Pattern

```dockerfile
# All microservices follow this pattern
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 go build \
    -ldflags="-w -s" \
    -o /app/service \
    ./services/SERVICE_NAME

FROM alpine:3.19

RUN adduser -u 1001 -S appuser
WORKDIR /app
COPY --from=builder /app/service .
USER appuser

EXPOSE 8081 50051
ENTRYPOINT ["/app/service"]
```

### Running All Services

```bash
# Build all services
make build-services

# Start production environment
make docker-prod

# View logs
make docker-prod-logs

# Stop all
make docker-prod-down
```

---

## 📖 Container Networking

### Network Configuration

```yaml
networks:
  ecommerce-network:
    driver: bridge
    ipam:
      config:
        - subnet: 172.28.0.0/16
```

### Service Discovery

```
┌─────────────────────────────────────────────────────────────┐
│                    Docker Network                            │
│                                                              │
│  ┌─────────┐      ┌─────────┐      ┌─────────┐             │
│  │  API    │──────│ Product │──────│  Order  │             │
│  │ :8080   │      │ :8081   │      │  :8082  │             │
│  └─────────┘      └─────────┘      └─────────┘             │
│       │                │                │                   │
│       └────────────────┼────────────────┘                   │
│                        │                                     │
│                  ┌─────┴─────┐                              │
│                  │  Postgres │                              │
│                  │   :5432   │                              │
│                  └───────────┘                              │
│                                                              │
│  Services communicate using service names:                  │
│  - postgres:5432                                            │
│  - redis:6379                                               │
│  - product-service:50051                                    │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 Nginx Reverse Proxy

### Load Balancer Configuration

```nginx
upstream api_backend {
    least_conn;
    server api:8080 weight=1 max_fails=3 fail_timeout=30s;
    keepalive 32;
}

server {
    listen 80;
    server_name _;
    
    # Security Headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    
    location /api/ {
        proxy_pass http://api_backend;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

---

## 📖 .dockerignore

### Excluding Unnecessary Files

```
# Git
.git
.gitignore

# IDE
.idea/
.vscode/

# Build artifacts
bin/
*.exe

# Documentation
docs/
*.md

# Tests
*_test.go
coverage.out

# Docker files (prevent recursive copy)
Dockerfile*
docker-compose*.yml
```

### Impact on Build

| With .dockerignore | Without |
|-------------------|---------|
| Build context: 10MB | Build context: 500MB |
| Build time: 30s | Build time: 2min |
| Layer caching works | Cache invalidated |

---

## 🏃 Running the Application

### Development

```bash
# Start all services
make docker-up

# Run migrations
make migrate-up

# Start dev environment with hot reload
make docker-dev

# View logs
make docker-logs
```

### Production

```bash
# Build production image
make docker-build

# Start production
make docker-prod

# Scale services
docker compose -f docker-compose.prod.yml up -d --scale api=3

# View logs
make docker-prod-logs
```

---

## ✅ Verification

### Check Container Status

```bash
# List running containers
docker ps

# Check health
docker inspect --format='{{.State.Health.Status}}' ecommerce-api

# View resource usage
docker stats
```

### Test Health Endpoint

```bash
curl http://localhost:8080/api/v1/health
```

Expected response:
```json
{
    "status": "healthy",
    "version": "v1.0.0",
    "uptime": "1h30m15s"
}
```

---

## 🎯 Best Practices

### 1. Use Specific Tags

```dockerfile
# Good
FROM golang:1.21-alpine

# Bad
FROM golang:latest
```

### 2. Order Instructions for Caching

```dockerfile
# Dependencies change less often
COPY go.mod go.sum ./
RUN go mod download

# Source code changes frequently
COPY . .
```

### 3. Run as Non-Root

```dockerfile
RUN adduser -u 1001 -S appuser
USER appuser
```

### 4. Use Health Checks

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s \
    CMD wget --spider http://localhost:8080/health
```

### 5. Minimize Image Size

```dockerfile
# Use alpine base
FROM alpine:3.19

# Remove unnecessary packages
RUN apk add --no-cache ca-certificates
```

---

## 📝 Exercises

1. **Add Docker secrets** - Manage sensitive data securely

2. **Implement logging driver** - Configure centralized logging

3. **Add resource limits** - Set memory and CPU limits for all services

4. **Create health checks** - Add comprehensive health checks for all services

---

## 🔜 Next Chapter

In **Chapter 27: Kubernetes Deployment**, we'll:
- Deploy to Kubernetes
- Create Deployment and Service manifests
- Configure Ingress
- Implement Horizontal Pod Autoscaling
- Manage secrets with Kubernetes

---

## 📚 Additional Resources

- [Docker Documentation](https://docs.docker.com/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [Multi-Stage Builds](https://docs.docker.com/develop/develop-images/multistage-build/)
- [Docker Security Best Practices](https://docs.docker.com/develop/security-best-practices/)
- [Air - Live Reload](https://github.com/cosmtrek/air)

