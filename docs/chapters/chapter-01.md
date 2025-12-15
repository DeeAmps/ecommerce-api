# Chapter 1: Project Setup & Go Fundamentals

> **Branch:** `chapter-01-project-setup`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Understand Go project structure and best practices
- Set up a professional development environment
- Use Go modules for dependency management
- Implement configuration management with Viper
- Add structured logging with zerolog
- Create a basic HTTP server with graceful shutdown

---

## 📚 Prerequisites

Before starting, ensure you have:

1. **Go 1.21+** installed
   ```bash
   go version
   # Should output: go version go1.21.x ...
   ```

2. **Docker & Docker Compose** installed
   ```bash
   docker --version
   docker-compose --version
   ```

3. **A code editor** (VS Code with Go extension recommended)

4. **Git** for version control
   ```bash
   git --version
   ```

---

## 🏗️ Project Structure Explained

Let's understand our project structure:

```
go-ecommerce/
├── cmd/                    # Application entry points
│   └── api/
│       └── main.go         # API server entry point
├── internal/               # Private application code
│   ├── config/             # Configuration management
│   ├── handlers/           # HTTP request handlers
│   ├── middleware/         # HTTP middleware
│   ├── models/             # Data models/entities
│   ├── repository/         # Data access layer
│   ├── services/           # Business logic layer
│   └── utils/              # Utility functions
├── pkg/                    # Public packages (can be imported by other projects)
├── migrations/             # Database migrations
├── scripts/                # Build and utility scripts
├── docs/                   # Documentation
├── docker/                 # Docker configurations
├── deployments/            # Kubernetes manifests
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── Makefile                # Build automation
├── docker-compose.yml      # Local development services
└── .env.example            # Environment template
```

### Why This Structure?

| Directory | Purpose |
|-----------|---------|
| `cmd/` | Entry points for different applications (API, workers, CLI) |
| `internal/` | Code that shouldn't be imported by other projects |
| `pkg/` | Code that can be safely imported by external projects |
| `migrations/` | Database schema versions for reproducible deployments |

---

## 📖 Step-by-Step Tutorial

### Step 1: Initialize Go Module

```bash
# Create project directory
mkdir go-ecommerce && cd go-ecommerce

# Initialize Go module
go mod init github.com/yourusername/go-ecommerce
```

**What is a Go Module?**
A Go module is a collection of packages with a `go.mod` file at the root. It defines:
- The module path (import path prefix)
- Go version requirement
- Dependencies and their versions

### Step 2: Install Dependencies

```bash
# HTTP Router - Chi (lightweight and idiomatic)
go get github.com/go-chi/chi/v5

# Configuration management - Viper
go get github.com/spf13/viper

# Structured logging - zerolog
go get github.com/rs/zerolog
```

### Step 3: Create Configuration Module

Create `internal/config/config.go`:

```go
package config

import (
    "github.com/spf13/viper"
)

type Config struct {
    App AppConfig
}

type AppConfig struct {
    Name  string
    Env   string
    Port  int
    Debug bool
}

func Load() (*Config, error) {
    // Setup Viper
    viper.SetConfigName(".env")
    viper.SetConfigType("env")
    viper.AddConfigPath(".")
    
    // Read config file (optional)
    viper.ReadInConfig()
    
    // Enable environment variables
    viper.AutomaticEnv()
    
    // Set defaults
    viper.SetDefault("APP_NAME", "go-ecommerce")
    viper.SetDefault("APP_PORT", 8080)
    
    return &Config{
        App: AppConfig{
            Name:  viper.GetString("APP_NAME"),
            Env:   viper.GetString("APP_ENV"),
            Port:  viper.GetInt("APP_PORT"),
            Debug: viper.GetBool("APP_DEBUG"),
        },
    }, nil
}
```

**Why Viper?**
- Reads from JSON, YAML, TOML, ENV files
- Reads from environment variables
- Has sensible defaults
- Live watching of config files

### Step 4: Create Main Entry Point

Create `cmd/api/main.go`:

```go
package main

import (
    "context"
    "fmt"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"

    "github.com/yourusername/go-ecommerce/internal/config"
)

func main() {
    // Setup logger
    setupLogger()
    
    log.Info().Msg("Starting Go E-Commerce API...")
    
    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        log.Fatal().Err(err).Msg("Failed to load configuration")
    }
    
    // Setup router
    router := setupRouter()
    
    // Create HTTP server
    server := &http.Server{
        Addr:         fmt.Sprintf(":%d", cfg.App.Port),
        Handler:      router,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }
    
    // Start server
    go func() {
        log.Info().Int("port", cfg.App.Port).Msg("HTTP server is running")
        if err := server.ListenAndServe(); err != http.ErrServerClosed {
            log.Fatal().Err(err).Msg("HTTP server failed")
        }
    }()
    
    // Graceful shutdown
    gracefulShutdown(server)
}
```

### Step 5: Understanding Graceful Shutdown

Graceful shutdown is crucial for production systems:

```go
func gracefulShutdown(server *http.Server) {
    // Create channel for OS signals
    quit := make(chan os.Signal, 1)
    
    // Listen for SIGINT and SIGTERM
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    
    // Block until signal received
    sig := <-quit
    log.Info().Str("signal", sig.String()).Msg("Shutting down...")
    
    // Create timeout context
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    // Shutdown server
    if err := server.Shutdown(ctx); err != nil {
        log.Error().Err(err).Msg("Forced shutdown")
    }
    
    log.Info().Msg("Server exited")
}
```

**Why Graceful Shutdown?**
- Allows in-flight requests to complete
- Prevents data corruption
- Required for zero-downtime deployments
- Kubernetes/Docker expect this behavior

---

## 🏃 Running the Application

### Option 1: Direct Run

```bash
# Copy environment file
cp .env.example .env

# Run the application
go run cmd/api/main.go
```

### Option 2: Using Make

```bash
make run
```

### Option 3: Build and Run Binary

```bash
make build
./bin/api
```

---

## ✅ Testing Your Setup

### Health Check

```bash
curl http://localhost:8080/api/v1/health
```

Expected response:
```json
{
    "status": "healthy",
    "message": "Go E-Commerce API is running"
}
```

### API Info

```bash
curl http://localhost:8080/api/v1/info
```

---

## 🧠 Key Concepts Review

### 1. Go Modules
- `go.mod` - Module definition
- `go.sum` - Dependency checksums
- `go mod tidy` - Clean up dependencies

### 2. Project Layout
- `cmd/` - Entry points
- `internal/` - Private code
- `pkg/` - Public code

### 3. Configuration
- Environment variables take precedence
- `.env` file for development
- Defaults as fallback

### 4. HTTP Server
- Use timeouts to prevent resource exhaustion
- Implement graceful shutdown
- Middleware for cross-cutting concerns

---

## 📝 Exercises

1. **Add a new endpoint** `/api/v1/version` that returns the API version

2. **Add a configuration option** for the server read timeout

3. **Create a custom middleware** that logs the response time for each request

4. **Modify the logger** to include the environment in all log messages

---

## 🔜 Next Chapter

In **Chapter 2: Database Design & PostgreSQL**, we'll:
- Design the e-commerce database schema
- Set up PostgreSQL with Docker
- Implement database migrations
- Connect to the database using pgx

---

## 📚 Additional Resources

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
- [Viper Documentation](https://github.com/spf13/viper)
- [zerolog Documentation](https://github.com/rs/zerolog)
- [Chi Router](https://github.com/go-chi/chi)

