# Performance Tuning Guide

## Chapter 30: Production Best Practices

---

## 1. Go Application Optimization

### GOMAXPROCS
```go
import _ "go.uber.org/automaxprocs"
// Automatically sets GOMAXPROCS to match container CPU quota
```

### Memory Management
```go
// Use sync.Pool for frequently allocated objects
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func process() {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufferPool.Put(buf)
    }()
    // Use buffer...
}
```

### Profiling
```bash
# CPU profiling
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30

# Memory profiling
go tool pprof http://localhost:8080/debug/pprof/heap

# Goroutine analysis
go tool pprof http://localhost:8080/debug/pprof/goroutine
```

---

## 2. Database Optimization

### Connection Pool Settings
```yaml
# Recommended settings
DB_MAX_OPEN_CONNS: 25      # Max open connections
DB_MAX_IDLE_CONNS: 5       # Max idle connections
DB_CONN_MAX_LIFETIME: 5m   # Connection lifetime
DB_CONN_MAX_IDLE_TIME: 1m  # Idle connection timeout
```

### Query Optimization
```sql
-- Add indexes for common queries
CREATE INDEX CONCURRENTLY idx_orders_user_id ON orders(user_id);
CREATE INDEX CONCURRENTLY idx_orders_status ON orders(status);
CREATE INDEX CONCURRENTLY idx_orders_created_at ON orders(created_at DESC);

-- Use EXPLAIN ANALYZE
EXPLAIN (ANALYZE, BUFFERS, FORMAT TEXT) 
SELECT * FROM orders WHERE user_id = $1 ORDER BY created_at DESC LIMIT 10;
```

### Query Patterns
```go
// BAD: N+1 queries
for _, order := range orders {
    items, _ := repo.GetOrderItems(order.ID)
}

// GOOD: Single query with JOIN
SELECT o.*, oi.* FROM orders o
LEFT JOIN order_items oi ON oi.order_id = o.id
WHERE o.user_id = $1
```

---

## 3. Redis Optimization

### Connection Settings
```yaml
REDIS_POOL_SIZE: 10
REDIS_MIN_IDLE_CONNS: 5
REDIS_MAX_RETRIES: 3
REDIS_DIAL_TIMEOUT: 5s
REDIS_READ_TIMEOUT: 3s
REDIS_WRITE_TIMEOUT: 3s
```

### Caching Strategies
```go
// Cache-aside pattern
func GetProduct(ctx context.Context, id string) (*Product, error) {
    // Try cache first
    cached, err := cache.Get(ctx, "product:"+id)
    if err == nil {
        return deserialize(cached)
    }
    
    // Cache miss - fetch from DB
    product, err := db.GetProduct(ctx, id)
    if err != nil {
        return nil, err
    }
    
    // Store in cache
    cache.Set(ctx, "product:"+id, serialize(product), 5*time.Minute)
    return product, nil
}
```

### Key Design
```
# Good key patterns
product:{id}              # Single product
user:{id}:cart            # User's cart
session:{token}           # Session data
rate_limit:{ip}:{endpoint} # Rate limiting

# Avoid
product_123               # No namespace
user_cart_456             # Inconsistent format
```

---

## 4. HTTP Server Tuning

### Server Configuration
```go
server := &http.Server{
    Addr:           ":8080",
    Handler:        router,
    ReadTimeout:    15 * time.Second,
    WriteTimeout:   15 * time.Second,
    IdleTimeout:    60 * time.Second,
    MaxHeaderBytes: 1 << 20, // 1MB
}
```

### Middleware Order
```go
// Optimal middleware order (fastest checks first)
router.Use(
    middleware.RequestID,      // Fast - generates UUID
    middleware.RealIP,         // Fast - extracts IP
    middleware.RateLimiter,    // Fast - rejects early
    middleware.Logger,         // Medium - logs request
    middleware.Recoverer,      // Medium - panic recovery
    middleware.Timeout(30s),   // Context deadline
    middleware.Auth,           // Slower - validates JWT
)
```

---

## 5. Kubernetes Resource Tuning

### Resource Requests/Limits
```yaml
resources:
  requests:
    cpu: "100m"      # 0.1 CPU cores
    memory: "128Mi"  # Starting memory
  limits:
    cpu: "500m"      # Max 0.5 CPU cores
    memory: "512Mi"  # Max memory (OOM killed if exceeded)
```

### HPA Configuration
```yaml
behavior:
  scaleDown:
    stabilizationWindowSeconds: 300  # Wait 5 min before scaling down
    policies:
      - type: Percent
        value: 10        # Scale down by 10%
        periodSeconds: 60
  scaleUp:
    stabilizationWindowSeconds: 60
    policies:
      - type: Percent
        value: 100       # Double pods
        periodSeconds: 15
      - type: Pods
        value: 4         # Or add 4 pods
        periodSeconds: 15
```

---

## 6. Network Optimization

### Keep-Alive Connections
```go
// HTTP client with connection pooling
client := &http.Client{
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
        DisableCompression:  false,
    },
    Timeout: 30 * time.Second,
}
```

### gRPC Settings
```go
opts := []grpc.DialOption{
    grpc.WithKeepaliveParams(keepalive.ClientParameters{
        Time:                10 * time.Second,
        Timeout:             3 * time.Second,
        PermitWithoutStream: true,
    }),
    grpc.WithDefaultCallOptions(
        grpc.MaxCallRecvMsgSize(16*1024*1024), // 16MB
    ),
}
```

---

## 7. Monitoring for Performance

### Key Metrics to Watch
```promql
# Request rate
sum(rate(http_requests_total[5m]))

# Error rate
sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))

# Latency percentiles
histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))

# Database connection usage
pg_stat_activity_count / pg_settings_max_connections

# Memory usage
container_memory_usage_bytes / container_spec_memory_limit_bytes
```

### Alert Thresholds
| Metric | Warning | Critical |
|--------|---------|----------|
| Error Rate | > 1% | > 5% |
| P95 Latency | > 200ms | > 500ms |
| CPU Usage | > 70% | > 90% |
| Memory Usage | > 80% | > 95% |
| DB Connections | > 80% | > 95% |

---

## 8. Performance Testing

### Load Testing with k6
```javascript
// load-test.js
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    stages: [
        { duration: '2m', target: 100 },  // Ramp up
        { duration: '5m', target: 100 },  // Stay at 100 users
        { duration: '2m', target: 200 },  // Ramp up more
        { duration: '5m', target: 200 },  // Stay at 200
        { duration: '2m', target: 0 },    // Ramp down
    ],
    thresholds: {
        http_req_duration: ['p(95)<200'],
        http_req_failed: ['rate<0.01'],
    },
};

export default function() {
    const res = http.get('https://api.example.com/api/v1/products');
    check(res, {
        'status is 200': (r) => r.status === 200,
        'response time < 200ms': (r) => r.timings.duration < 200,
    });
    sleep(1);
}
```

```bash
# Run load test
k6 run load-test.js
```

