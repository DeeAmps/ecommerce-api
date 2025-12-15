# Chapter 20: Monitoring & Observability

> **Branch:** `chapter-20-monitoring`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Set up distributed tracing with Jaeger
- Integrate OpenTelemetry
- Trace HTTP requests, database queries, and cache operations
- Create observability dashboards

---

## 📚 Prerequisites

- Completed Chapters 1-19
- Jaeger running (via Docker)
- Understanding of observability concepts

---

## 🔭 Observability Overview

### The Three Pillars (Recap)

| Pillar | Tool | What it shows |
|--------|------|---------------|
| **Logs** | slog | What happened |
| **Metrics** | Prometheus | How many/much |
| **Traces** | Jaeger | Request flow |

### Why Tracing?

```
┌─────────────────────────────────────────────────────────────┐
│                Request Flow Visualization                    │
│                                                              │
│  Gateway ────► User Service ────► Database                  │
│     │                │                                       │
│     │                └──────────► Cache                     │
│     │                                                        │
│     └──────► Product Service ────► Search                   │
│                      │                                       │
│                      └──────────► Database                  │
│                                                              │
│  Without tracing: 🤷 "Something is slow"                    │
│  With tracing: 📊 "Product search takes 200ms"              │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 OpenTelemetry Setup

### Tracer Configuration

```go
type TracerConfig struct {
    ServiceName    string
    ServiceVersion string
    Environment    string
    JaegerEndpoint string
    SampleRate     float64
}

func NewTracer(cfg *TracerConfig) (*Tracer, error) {
    // Create OTLP exporter
    client := otlptracegrpc.NewClient(
        otlptracegrpc.WithEndpoint(cfg.JaegerEndpoint),
        otlptracegrpc.WithInsecure(),
    )
    
    exporter, _ := otlptrace.New(context.Background(), client)
    
    // Create resource
    res, _ := resource.New(context.Background(),
        resource.WithAttributes(
            semconv.ServiceName(cfg.ServiceName),
            semconv.ServiceVersion(cfg.ServiceVersion),
        ),
    )
    
    // Create provider
    provider := sdktrace.NewTracerProvider(
        sdktrace.WithBatcher(exporter),
        sdktrace.WithResource(res),
        sdktrace.WithSampler(sdktrace.TraceIDRatioBased(cfg.SampleRate)),
    )
    
    otel.SetTracerProvider(provider)
    return &Tracer{tracer: provider.Tracer(cfg.ServiceName)}, nil
}
```

### HTTP Middleware

```go
func (t *Tracer) HTTPMiddleware() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extract trace context from headers
            ctx := otel.GetTextMapPropagator().Extract(r.Context(), 
                propagation.HeaderCarrier(r.Header))
            
            // Start span
            ctx, span := t.tracer.Start(ctx, r.URL.Path,
                trace.WithSpanKind(trace.SpanKindServer),
                trace.WithAttributes(
                    semconv.HTTPMethod(r.Method),
                    semconv.HTTPURL(r.URL.String()),
                ),
            )
            defer span.End()
            
            // Capture status code
            wrapped := &responseWriter{ResponseWriter: w}
            next.ServeHTTP(wrapped, r.WithContext(ctx))
            
            span.SetAttributes(semconv.HTTPStatusCode(wrapped.statusCode))
        })
    }
}
```

---

## 📖 Tracing Database Queries

```go
func (t *Tracer) TraceDBQuery(ctx context.Context, operation, query string) (context.Context, trace.Span) {
    return t.tracer.Start(ctx, "db."+operation,
        trace.WithSpanKind(trace.SpanKindClient),
        trace.WithAttributes(
            semconv.DBSystemPostgreSQL,
            semconv.DBOperation(operation),
            semconv.DBStatement(query),
        ),
    )
}

// Usage in repository
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
    ctx, span := tracer.TraceDBQuery(ctx, "select", "SELECT * FROM users WHERE id = $1")
    defer span.End()
    
    var user User
    err := r.db.QueryRow(ctx, query, id).Scan(&user)
    if err != nil {
        span.RecordError(err)
    }
    return &user, err
}
```

---

## 📖 Tracing Cache Operations

```go
func (t *Tracer) TraceCacheOperation(ctx context.Context, operation, key string) (context.Context, trace.Span) {
    return t.tracer.Start(ctx, "cache."+operation,
        trace.WithSpanKind(trace.SpanKindClient),
        trace.WithAttributes(
            semconv.DBSystemRedis,
            attribute.String("cache.key", key),
        ),
    )
}

// Usage
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
    ctx, span := tracer.TraceCacheOperation(ctx, "GET", key)
    defer span.End()
    
    result, err := c.redis.Get(ctx, key).Result()
    if err == redis.Nil {
        span.SetAttributes(attribute.Bool("cache.hit", false))
    } else {
        span.SetAttributes(attribute.Bool("cache.hit", true))
    }
    return result, err
}
```

---

## 📖 Tracing HTTP Clients

```go
func (t *Tracer) TraceHTTPRequest(ctx context.Context, method, url string) (context.Context, trace.Span) {
    return t.tracer.Start(ctx, "http."+method,
        trace.WithSpanKind(trace.SpanKindClient),
        trace.WithAttributes(
            semconv.HTTPMethod(method),
            semconv.HTTPURL(url),
        ),
    )
}

// Usage
func (c *PaymentClient) Charge(ctx context.Context, amount float64) error {
    ctx, span := tracer.TraceHTTPRequest(ctx, "POST", "https://api.stripe.com/v1/charges")
    defer span.End()
    
    req, _ := http.NewRequestWithContext(ctx, "POST", url, body)
    
    // Inject trace context into outgoing request
    otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        span.RecordError(err)
    }
    span.SetAttributes(semconv.HTTPStatusCode(resp.StatusCode))
    return err
}
```

---

## 📖 Message Tracing

```go
// Publishing
func (p *Publisher) Publish(ctx context.Context, event *Event) error {
    ctx, span := tracer.TraceMessagePublish(ctx, event.Type)
    defer span.End()
    
    // Include trace context in message headers
    headers := make(map[string]string)
    otel.GetTextMapPropagator().Inject(ctx, propagation.MapCarrier(headers))
    
    return p.channel.Publish(exchange, event.Type, body)
}

// Consuming
func (s *Subscriber) handleMessage(ctx context.Context, msg amqp.Delivery) {
    // Extract trace context from message
    ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.MapCarrier(msg.Headers))
    
    ctx, span := tracer.TraceMessageConsume(ctx, msg.RoutingKey)
    defer span.End()
    
    // Process message
}
```

---

## 📖 Span Helpers

### Adding Attributes

```go
func AddSpanAttributes(ctx context.Context, attrs ...attribute.KeyValue) {
    span := trace.SpanFromContext(ctx)
    span.SetAttributes(attrs...)
}

// Usage
AddSpanAttributes(ctx,
    attribute.String("user.id", userID),
    attribute.String("order.id", orderID),
    attribute.Float64("order.total", 99.99),
)
```

### Recording Errors

```go
func RecordError(ctx context.Context, err error) {
    span := trace.SpanFromContext(ctx)
    span.RecordError(err)
    span.SetStatus(codes.Error, err.Error())
}
```

---

## 📊 Jaeger UI

### Viewing Traces

1. Navigate to `http://localhost:16686`
2. Select your service from dropdown
3. Click "Find Traces"

### Understanding the Waterfall

```
┌─────────────────────────────────────────────────────────────┐
│  GET /api/v1/products/123                        [250ms]    │
│  ├─ middleware.auth                              [5ms]      │
│  ├─ cache.GET product:123                        [2ms]      │
│  │   └─ MISS                                                │
│  ├─ db.select                                    [45ms]     │
│  ├─ cache.SET product:123                        [3ms]      │
│  └─ http.GET recommendations-service             [150ms]    │
│       ├─ db.select                               [100ms]    │
│       └─ cache.GET popular:category              [5ms]      │
└─────────────────────────────────────────────────────────────┘
```

---

## 🎯 Best Practices

### 1. Meaningful Span Names
```go
// Good
"db.users.select", "cache.product.get", "http.payment.charge"

// Bad
"operation", "do_thing", "handler"
```

### 2. Sampling
```go
// Development: 100%
sdktrace.TraceIDRatioBased(1.0)

// Production: 10%
sdktrace.TraceIDRatioBased(0.1)
```

### 3. Context Propagation
```go
// Always pass context through the call chain
func (s *Service) CreateOrder(ctx context.Context, ...) error {
    ctx, span := tracer.StartSpan(ctx, "CreateOrder")
    defer span.End()
    
    // Pass ctx to all downstream calls
    s.validateOrder(ctx, ...)
    s.chargePayment(ctx, ...)
    s.sendNotification(ctx, ...)
}
```

---

## 📝 Exercises

1. **Add custom metrics** - Business-specific Prometheus metrics

2. **Create alerts** - Alert on high latency or error rates

3. **Build dashboard** - Grafana dashboard for key metrics

4. **Implement log correlation** - Link logs to traces

---

## 🔜 Next Chapter

In **Chapter 21: Service Decomposition**, we'll:
- Extract microservices from the monolith
- Set up gRPC communication
- Implement service mesh basics
- Handle distributed data

---

## 📚 Additional Resources

- [OpenTelemetry Go](https://opentelemetry.io/docs/instrumentation/go/)
- [Jaeger Documentation](https://www.jaegertracing.io/docs/)
- [Distributed Tracing](https://microservices.io/patterns/observability/distributed-tracing.html)

