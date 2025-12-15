# Chapter 11: Redis Caching

> **Branch:** `chapter-11-redis-caching`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Set up Redis for caching
- Implement cache-aside pattern
- Create rate limiting with sliding window
- Use distributed locking
- Warm caches for performance

---

## 📚 Prerequisites

- Completed Chapters 1-10
- Redis running locally (via Docker)
- Understanding of caching concepts

---

## 🗄️ Caching Overview

### Cache-Aside Pattern

```
┌─────────────────────────────────────────────────────────────┐
│                    Request Flow                              │
│                                                              │
│  1. Request ────────────────────────────────────────┐       │
│                                                      │       │
│  2. Check Cache ─────► Redis ─────► Hit? ──Yes──┐   │       │
│                          │                        │   │       │
│                          No                       │   │       │
│                          │                        │   │       │
│  3. Query Database ◄─────┘                       │   │       │
│        │                                          │   │       │
│        ▼                                          │   │       │
│  4. Store in Cache ──────► Redis                 │   │       │
│        │                                          │   │       │
│        ▼                                          ▼   │       │
│  5. Return Response ◄─────────────────────────────────┘     │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### When to Cache

| Cache | Don't Cache |
|-------|-------------|
| Frequently accessed data | User-specific sensitive data |
| Expensive computations | Rapidly changing data |
| API responses | Session tokens (use separate store) |
| Database query results | Large binary files |

---

## 📖 Implementation

### Redis Client

```go
// Connect to Redis
client := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    Password: "",
    DB:       0,
})

// Basic operations
client.Set(ctx, "key", "value", 15*time.Minute)
val, _ := client.Get(ctx, "key").Result()
client.Del(ctx, "key")
```

### Cache Service

```go
// Get product with cache-aside pattern
func (s *CacheService) GetProduct(ctx context.Context, id uuid.UUID) (*Product, error) {
    key := "product:" + id.String()
    
    // Try cache first
    var product Product
    if err := s.redis.Get(ctx, key, &product); err == nil {
        return &product, nil  // Cache hit!
    }
    
    // Cache miss - load from database
    product, err := s.productRepo.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }
    
    // Store in cache for next time
    s.redis.Set(ctx, key, product, 15*time.Minute)
    
    return product, nil
}
```

### Cache Invalidation

```go
// Invalidate on update
func (s *ProductService) Update(ctx context.Context, product *Product) error {
    // Update database
    if err := s.repo.Update(ctx, product); err != nil {
        return err
    }
    
    // Invalidate cache
    s.cache.InvalidateProduct(ctx, product.ID)
    s.cache.InvalidateProductLists(ctx)  // Lists may contain this product
    
    return nil
}

// Pattern-based invalidation
func (s *CacheService) InvalidateProductLists(ctx context.Context) error {
    return s.redis.DeleteByPattern(ctx, "products:*")
}
```

---

## 📖 Rate Limiting

### Sliding Window Algorithm

```go
func (s *CacheService) CheckRateLimit(ctx context.Context, identifier string, limit int64, window time.Duration) (*RateLimitResult, error) {
    key := "ratelimit:" + identifier
    now := time.Now().UnixNano()
    windowStart := now - window.Nanoseconds()

    // Remove old entries
    s.redis.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

    // Count current entries
    count, _ := s.redis.ZCount(ctx, key, fmt.Sprintf("%d", windowStart), fmt.Sprintf("%d", now))

    result := &RateLimitResult{
        Allowed:   count < limit,
        Remaining: limit - count - 1,
        ResetAt:   (now + window.Nanoseconds()) / 1e9,
    }

    if result.Allowed {
        // Add current request
        s.redis.ZAdd(ctx, key, float64(now), fmt.Sprintf("%d", now))
        s.redis.Expire(ctx, key, window)
    }

    return result, nil
}
```

### Rate Limit Middleware

```go
func RateLimiter(cache *CacheService, limit int64, window time.Duration) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ip := GetClientIP(r)
            
            result, _ := cache.CheckRateLimit(r.Context(), ip, limit, window)
            
            // Set headers
            w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(limit, 10))
            w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(result.Remaining, 10))
            
            if !result.Allowed {
                http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}
```

---

## 📖 Distributed Locking

### Acquire Lock

```go
func (s *CacheService) AcquireLock(ctx context.Context, key string, ttl time.Duration) (*Lock, error) {
    lockKey := "lock:" + key
    lockValue := uuid.New().String()

    // SetNX = SET if Not eXists
    acquired, err := s.redis.SetNX(ctx, lockKey, lockValue, ttl)
    if err != nil || !acquired {
        return nil, fmt.Errorf("lock already held")
    }

    return &Lock{Key: lockKey, Value: lockValue}, nil
}

// Release with Lua script (atomic check-and-delete)
func (s *CacheService) ReleaseLock(ctx context.Context, lock *Lock) error {
    script := `
        if redis.call("get", KEYS[1]) == ARGV[1] then
            return redis.call("del", KEYS[1])
        else
            return 0
        end
    `
    return s.redis.Eval(ctx, script, []string{lock.Key}, lock.Value).Err()
}
```

### Usage Example

```go
// Prevent duplicate order processing
func (s *OrderService) ProcessPayment(ctx context.Context, orderID uuid.UUID) error {
    lock, err := s.cache.AcquireLock(ctx, "order:"+orderID.String(), 30*time.Second)
    if err != nil {
        return fmt.Errorf("order already being processed")
    }
    defer s.cache.ReleaseLock(ctx, lock)

    // Process payment safely...
    return nil
}
```

---

## 📖 Cache Warming

```go
// Warm cache on application startup
func (s *CacheService) WarmProductCache(ctx context.Context) error {
    // Get top products
    products, _ := s.productRepo.GetTopProducts(ctx, 100)
    
    for _, product := range products {
        s.SetProduct(ctx, product)
    }
    
    // Get category tree
    categories, _ := s.categoryRepo.GetTree(ctx)
    s.SetCategoryTree(ctx, categories)
    
    return nil
}
```

---

## 🎯 Best Practices

### 1. Set Appropriate TTLs
```go
const (
    ProductCacheDuration  = 15 * time.Minute  // Products change occasionally
    CategoryCacheDuration = 30 * time.Minute  // Categories rarely change
    SessionCacheDuration  = 24 * time.Hour    // Sessions last a day
)
```

### 2. Use Cache Prefixes
```go
const (
    ProductPrefix  = "product:"
    CategoryPrefix = "category:"
    SessionPrefix  = "session:"
)
```

### 3. Handle Cache Failures Gracefully
```go
product, err := cache.GetProduct(ctx, id)
if err != nil {
    // Cache miss or error - fall back to database
    product, err = repo.GetByID(ctx, id)
}
```

### 4. Invalidate Related Caches
```go
// When product changes, invalidate:
// 1. Product cache
// 2. Category product lists
// 3. Search results containing product
```

---

## 📝 Exercises

1. **Implement cache metrics** - Track hit/miss ratios

2. **Add cache stampede protection** - Prevent thundering herd

3. **Create cache preloading** - Background refresh before expiry

4. **Implement multi-level caching** - Local + Redis

---

## 🔜 Next Chapter

In **Chapter 12: Search with Elasticsearch**, we'll:
- Index products for full-text search
- Implement faceted search
- Add autocomplete suggestions
- Sync data between PostgreSQL and Elasticsearch

---

## 📚 Additional Resources

- [Redis Documentation](https://redis.io/docs/)
- [go-redis Library](https://github.com/redis/go-redis)
- [Caching Strategies](https://codeahoy.com/2017/08/11/caching-strategies-and-how-to-choose-the-right-one/)

