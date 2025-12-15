# Chapter 14: Logging & Monitoring

> **Branch:** `chapter-14-logging-monitoring`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Set up structured logging with slog
- Create health check endpoints
- Implement Prometheus metrics
- Add request/response logging
- Build an observability foundation

---

## 📚 Prerequisites

- Completed Chapters 1-13
- Prometheus running (via Docker)
- Understanding of observability concepts

---

## 📊 Observability Overview

### The Three Pillars

| Pillar | Tool | Purpose |
|--------|------|---------|
| **Logs** | slog | What happened |
| **Metrics** | Prometheus | How much/many |
| **Traces** | Jaeger | Request flow |

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Observability Stack                       │
│                                                              │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐              │
│  │   API    │────│  Metrics │────│Prometheus│              │
│  │  Server  │    │Middleware│    │          │              │
│  └────┬─────┘    └──────────┘    └────┬─────┘              │
│       │                                │                    │
│       │    ┌──────────┐               │                    │
│       │────│  Logger  │───► stdout    │                    │
│       │    └──────────┘               │                    │
│       │                               ▼                    │
│       │                         ┌──────────┐               │
│       │                         │ Grafana  │               │
│       │                         └──────────┘               │
│       │                                                    │
│       │    ┌──────────┐    ┌──────────┐                   │
│       └────│  Tracer  │────│  Jaeger  │                   │
│            └──────────┘    └──────────┘                   │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 Structured Logging

### Logger Setup

```go
func NewLogger(cfg *config.LoggingConfig) *Logger {
    opts := &slog.HandlerOptions{
        Level:     slog.LevelInfo,
        AddSource: cfg.Level == "debug",
    }

    var handler slog.Handler
    switch cfg.Format {
    case "json":
        handler = slog.NewJSONHandler(os.Stdout, opts)
    default:
        handler = slog.NewTextHandler(os.Stdout, opts)
    }

    return &Logger{Logger: slog.New(handler)}
}
```

### JSON Log Output

```json
{
    "time": "2024-01-15T10:30:00Z",
    "level": "INFO",
    "msg": "HTTP request",
    "request_id": "abc123",
    "method": "GET",
    "path": "/api/v1/products",
    "status": 200,
    "duration_ms": 45
}
```

### Context-Aware Logging

```go
// Add to context
ctx := observability.ContextWithLogger(r.Context(), logger)

// Retrieve from context
logger := observability.LoggerFromContext(ctx)
logger.Info("Processing order", "order_id", orderID)
```

---

## 📖 Health Checks

### Endpoints

```bash
# Liveness probe (is the app running?)
GET /healthz/live
# Response: {"status": "alive"}

# Readiness probe (can the app serve traffic?)
GET /healthz/ready
# Response:
{
    "status": "up",
    "version": "1.0.0",
    "uptime": "24h30m15s",
    "components": {
        "database": {
            "status": "up",
            "latency": "2ms",
            "last_checked": "2024-01-15T10:30:00Z"
        },
        "redis": {
            "status": "up",
            "latency": "1ms",
            "last_checked": "2024-01-15T10:30:00Z"
        }
    }
}
```

### Health Checker

```go
func (h *HealthChecker) Check(ctx context.Context) *HealthResponse {
    response := &HealthResponse{
        Status:     HealthStatusUp,
        Components: make(map[string]*ComponentHealth),
    }

    // Check database
    response.Components["database"] = h.checkDatabase(ctx)
    
    // Check Redis
    response.Components["redis"] = h.checkRedis(ctx)

    // Determine overall status
    for _, component := range response.Components {
        if component.Status == HealthStatusDown {
            response.Status = HealthStatusDown
            break
        }
    }

    return response
}
```

---

## 📖 Prometheus Metrics

### Metric Types

| Type | Use Case | Example |
|------|----------|---------|
| **Counter** | Counts things | Total requests |
| **Gauge** | Current value | Active connections |
| **Histogram** | Distributions | Request duration |
| **Summary** | Quantiles | Request latency |

### Application Metrics

```go
// HTTP metrics
HTTPRequestsTotal: prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total number of HTTP requests",
    },
    []string{"method", "path", "status"},
)

HTTPRequestDuration: prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Help:    "HTTP request duration",
        Buckets: prometheus.DefBuckets,
    },
    []string{"method", "path"},
)

// Business metrics
OrdersTotal: prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "orders_total",
        Help: "Total orders by status",
    },
    []string{"status"},
)
```

### Recording Metrics

```go
// In middleware
func MetricsMiddleware(metrics *Metrics) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            
            wrapped := &responseWriter{ResponseWriter: w}
            next.ServeHTTP(wrapped, r)
            
            duration := time.Since(start)
            metrics.RecordHTTPRequest(r.Method, r.URL.Path, wrapped.statusCode, duration)
        })
    }
}

// In service
func (s *OrderService) CreateOrder(ctx context.Context, ...) {
    // ... create order ...
    s.metrics.RecordOrder("created", order.Total, "USD")
}
```

### Prometheus Endpoint

```go
// Expose metrics at /metrics
r.Handle("/metrics", promhttp.Handler())
```

---

## 📖 Request Logging Middleware

```go
func LoggingMiddleware(logger *Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            
            // Get request ID
            requestID := r.Context().Value(RequestIDKey).(string)
            
            // Create request-scoped logger
            reqLogger := logger.WithRequestID(requestID)
            
            // Process request
            wrapped := &statusResponseWriter{ResponseWriter: w}
            next.ServeHTTP(wrapped, r)
            
            // Log request
            duration := time.Since(start)
            reqLogger.Info("HTTP request",
                "method", r.Method,
                "path", r.URL.Path,
                "status", wrapped.statusCode,
                "duration_ms", duration.Milliseconds(),
            )
        })
    }
}
```

---

## 📖 Grafana Dashboards

### Key Metrics to Display

```promql
# Request rate
rate(http_requests_total[5m])

# Error rate
rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m])

# P95 latency
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# Active users
increase(users_registered_total[24h])

# Orders per hour
increase(orders_total[1h])
```

---

## 🎯 Best Practices

### 1. Structured Logging
```go
// Good: Structured fields
logger.Info("Order created",
    "order_id", orderID,
    "user_id", userID,
    "total", order.Total,
)

// Bad: String concatenation
logger.Info("Order " + orderID + " created by " + userID)
```

### 2. Log Levels
```go
Debug  // Detailed debugging info
Info   // General operational info
Warn   // Something unexpected but not breaking
Error  // Something failed
```

### 3. Request IDs
```go
// Always include request ID for tracing
logger.WithRequestID(requestID).Info("Processing")
```

### 4. Sensitive Data
```go
// Never log sensitive data
logger.Info("User login",
    "user_id", userID,
    // "password", password,  // NEVER!
)
```

---

## 📝 Exercises

1. **Add custom metrics** - Track business KPIs

2. **Create Grafana dashboard** - Visualize metrics

3. **Add distributed tracing** - Implement Jaeger

4. **Set up alerts** - Alert on error rates

---

## 🔜 Next Chapter

In **Chapter 15: Security Hardening**, we'll:
- Implement CORS properly
- Add security headers
- Set up input sanitization
- Implement API key authentication
- Add audit logging

---

## 📚 Additional Resources

- [Go slog Package](https://pkg.go.dev/log/slog)
- [Prometheus Go Client](https://github.com/prometheus/client_golang)
- [Grafana Dashboards](https://grafana.com/docs/grafana/latest/dashboards/)
- [The Three Pillars of Observability](https://www.oreilly.com/library/view/distributed-systems-observability/9781492033431/)

