# Chapter 19: API Gateway Pattern

> **Branch:** `chapter-19-api-gateway`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Build an API gateway
- Implement request routing
- Add request transformation
- Handle service aggregation
- Implement circuit breaker pattern

---

## 📚 Prerequisites

- Completed Chapters 1-18
- Understanding of reverse proxies
- Familiarity with microservices patterns

---

## 🚪 API Gateway Overview

### Why API Gateway?

| Without Gateway | With Gateway |
|-----------------|--------------|
| Multiple endpoints | Single entry point |
| Client complexity | Simplified clients |
| Repeated auth | Centralized auth |
| No aggregation | Request aggregation |

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    API Gateway                               │
│                                                              │
│  ┌──────────┐                                               │
│  │  Client  │                                               │
│  └────┬─────┘                                               │
│       │                                                      │
│       ▼                                                      │
│  ┌─────────────────────────────────────────────────────┐   │
│  │                    GATEWAY                           │   │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐   │   │
│  │  │  Auth   │ │  Rate   │ │ Circuit │ │  Cache  │   │   │
│  │  │Middleware│ │ Limit  │ │ Breaker │ │         │   │   │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘   │   │
│  │                     │                               │   │
│  │              ┌──────┴──────┐                       │   │
│  │              │   Router    │                       │   │
│  │              └──────┬──────┘                       │   │
│  └─────────────────────┼───────────────────────────────┘   │
│                        │                                    │
│       ┌────────────────┼────────────────┐                  │
│       │                │                 │                  │
│       ▼                ▼                 ▼                  │
│  ┌─────────┐     ┌─────────┐      ┌─────────┐             │
│  │  User   │     │ Product │      │  Order  │             │
│  │ Service │     │ Service │      │ Service │             │
│  └─────────┘     └─────────┘      └─────────┘             │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 Gateway Implementation

### Service Registration

```go
type Gateway struct {
    services map[string]*ServiceConfig
    proxies  map[string]*httputil.ReverseProxy
}

func (g *Gateway) RegisterService(cfg *ServiceConfig) error {
    target, _ := url.Parse(cfg.BaseURL)
    proxy := httputil.NewSingleHostReverseProxy(target)
    
    // Customize director
    proxy.Director = func(req *http.Request) {
        req.URL.Host = target.Host
        req.URL.Scheme = target.Scheme
        
        // Add custom headers
        for key, value := range cfg.Headers {
            req.Header.Set(key, value)
        }
    }
    
    g.services[cfg.Name] = cfg
    g.proxies[cfg.Name] = proxy
    return nil
}
```

### Route Configuration

```go
type RouteConfig struct {
    Path        string   `json:"path"`
    Methods     []string `json:"methods"`
    ServiceName string   `json:"service_name"`
    TargetPath  string   `json:"target_path"`
    RateLimit   int      `json:"rate_limit"`
    Auth        bool     `json:"auth"`
}

func (g *Gateway) BuildRouter() *chi.Mux {
    r := chi.NewRouter()
    
    for _, route := range g.routes {
        proxy := g.proxies[route.ServiceName]
        handler := g.createHandler(route, proxy)
        
        for _, method := range route.Methods {
            r.Method(method, route.Path, handler)
        }
    }
    
    return r
}
```

---

## 📖 Circuit Breaker

### Pattern Overview

```
┌─────────────────────────────────────────────────────────────┐
│                Circuit Breaker States                        │
│                                                              │
│  CLOSED ──────► failures >= threshold ──────► OPEN          │
│    ▲                                            │            │
│    │                                            │ timeout    │
│    │                                            ▼            │
│    └────── success ◄────────────────── HALF-OPEN            │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### Implementation

```go
type CircuitBreaker struct {
    maxFailures int
    timeout     time.Duration
    failures    int
    state       CircuitState
    lastFailure time.Time
}

func (cb *CircuitBreaker) Allow() bool {
    switch cb.state {
    case CircuitClosed:
        return true
    case CircuitOpen:
        if time.Since(cb.lastFailure) > cb.timeout {
            cb.state = CircuitHalfOpen
            return true
        }
        return false
    case CircuitHalfOpen:
        return true
    }
    return false
}

func (cb *CircuitBreaker) RecordFailure() {
    cb.failures++
    cb.lastFailure = time.Now()
    
    if cb.failures >= cb.maxFailures {
        cb.state = CircuitOpen
    }
}
```

---

## 📖 Request Aggregation

### Combining Multiple Requests

```go
type AggregateRequest struct {
    Requests []SubRequest `json:"requests"`
}

type SubRequest struct {
    ID      string `json:"id"`
    Service string `json:"service"`
    Path    string `json:"path"`
    Method  string `json:"method"`
}

func (g *Gateway) HandleAggregate(w http.ResponseWriter, r *http.Request) {
    var aggReq AggregateRequest
    json.NewDecoder(r.Body).Decode(&aggReq)
    
    responses := make(map[string]SubResponse)
    var wg sync.WaitGroup
    
    for _, req := range aggReq.Requests {
        wg.Add(1)
        go func(req SubRequest) {
            defer wg.Done()
            responses[req.ID] = g.executeSubRequest(r.Context(), req)
        }(req)
    }
    
    wg.Wait()
    json.NewEncoder(w).Encode(responses)
}
```

### Example Usage

```bash
POST /gateway/aggregate
{
    "requests": [
        {"id": "user", "service": "user-service", "path": "/users/123", "method": "GET"},
        {"id": "orders", "service": "order-service", "path": "/users/123/orders", "method": "GET"},
        {"id": "cart", "service": "cart-service", "path": "/carts/current", "method": "GET"}
    ]
}
```

---

## 📖 API Versioning

### Versioning Strategies

| Strategy | Example |
|----------|---------|
| URL Path | `/v1/users`, `/v2/users` |
| Header | `X-API-Version: 2` |
| Query Param | `?version=2` |

### Version Middleware

```go
func VersionMiddleware(config *VersionConfig) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            version := config.DefaultVersion
            
            // Check header
            if v := r.Header.Get("X-API-Version"); v != "" {
                version = v
            }
            
            // Check path prefix
            for _, v := range config.Versions {
                if strings.HasPrefix(r.URL.Path, "/"+v+"/") {
                    version = v
                    r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+v)
                    break
                }
            }
            
            ctx := context.WithValue(r.Context(), "api_version", version)
            w.Header().Set("X-API-Version", version)
            
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

---

## 📖 Response Caching

```go
type ResponseCache struct {
    cache  map[string]*cachedResponse
    ttl    time.Duration
}

func (rc *ResponseCache) CacheMiddleware() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Only cache GET requests
            if r.Method != http.MethodGet {
                next.ServeHTTP(w, r)
                return
            }
            
            cacheKey := r.URL.String()
            
            // Check cache
            if cached, ok := rc.cache[cacheKey]; ok {
                if time.Since(cached.cachedAt) < rc.ttl {
                    w.Header().Set("X-Cache", "HIT")
                    w.Write(cached.body)
                    return
                }
            }
            
            // Capture and cache response
            recorder := &responseRecorder{ResponseWriter: w}
            next.ServeHTTP(recorder, r)
            
            rc.cache[cacheKey] = &cachedResponse{
                body:     recorder.body,
                cachedAt: time.Now(),
            }
            
            w.Header().Set("X-Cache", "MISS")
        })
    }
}
```

---

## 🎯 Best Practices

### 1. Health Checking
```go
func (g *Gateway) StartHealthChecker(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval)
    for range ticker.C {
        for _, service := range g.services {
            g.checkServiceHealth(ctx, service)
        }
    }
}
```

### 2. Graceful Degradation
```go
if !cb.Allow() {
    // Return cached response or fallback
    if cached := cache.Get(key); cached != nil {
        return cached
    }
    return defaultResponse
}
```

### 3. Request Timeouts
```go
ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
defer cancel()
```

---

## 📝 Exercises

1. **Add load balancing** - Round-robin between instances

2. **Implement retry logic** - With exponential backoff

3. **Add request validation** - JSON schema validation

4. **Create admin dashboard** - Monitor gateway metrics

---

## 🔜 Next Chapter

In **Chapter 20: Monitoring & Observability**, we'll:
- Set up Prometheus metrics
- Implement distributed tracing with Jaeger
- Create Grafana dashboards
- Add alerting

---

## 📚 Additional Resources

- [API Gateway Pattern](https://microservices.io/patterns/apigateway.html)
- [Circuit Breaker Pattern](https://martinfowler.com/bliki/CircuitBreaker.html)
- [Kong Gateway](https://docs.konghq.com/)

