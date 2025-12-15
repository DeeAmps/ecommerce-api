// Package cache - Cache Service
//
// Chapter 11: Redis Caching
// =========================
// High-level caching service for common operations

package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/yourusername/go-ecommerce/internal/models"
)

// Cache key prefixes
const (
	ProductPrefix     = "product:"
	ProductListPrefix = "products:"
	CategoryPrefix    = "category:"
	UserPrefix        = "user:"
	SessionPrefix     = "session:"
	CartPrefix        = "cart:"
	RateLimitPrefix   = "ratelimit:"
)

// Cache durations
const (
	ProductCacheDuration  = 15 * time.Minute
	CategoryCacheDuration = 30 * time.Minute
	UserCacheDuration     = 5 * time.Minute
	SessionCacheDuration  = 24 * time.Hour
	CartCacheDuration     = 7 * 24 * time.Hour
)

// CacheService provides high-level caching operations
type CacheService struct {
	redis *RedisClient
}

// NewCacheService creates a new CacheService
func NewCacheService(redis *RedisClient) *CacheService {
	return &CacheService{redis: redis}
}

// ============================================================
// PRODUCT CACHING
// ============================================================

// GetProduct retrieves a product from cache
func (s *CacheService) GetProduct(ctx context.Context, productID uuid.UUID) (*models.Product, error) {
	key := ProductPrefix + productID.String()
	
	var product models.Product
	if err := s.redis.Get(ctx, key, &product); err != nil {
		return nil, err
	}
	
	return &product, nil
}

// SetProduct stores a product in cache
func (s *CacheService) SetProduct(ctx context.Context, product *models.Product) error {
	key := ProductPrefix + product.ID.String()
	return s.redis.Set(ctx, key, product, ProductCacheDuration)
}

// InvalidateProduct removes a product from cache
func (s *CacheService) InvalidateProduct(ctx context.Context, productID uuid.UUID) error {
	key := ProductPrefix + productID.String()
	return s.redis.Delete(ctx, key)
}

// GetProductList retrieves a cached product list
func (s *CacheService) GetProductList(ctx context.Context, cacheKey string) ([]*models.Product, error) {
	key := ProductListPrefix + cacheKey
	
	var products []*models.Product
	if err := s.redis.Get(ctx, key, &products); err != nil {
		return nil, err
	}
	
	return products, nil
}

// SetProductList stores a product list in cache
func (s *CacheService) SetProductList(ctx context.Context, cacheKey string, products []*models.Product) error {
	key := ProductListPrefix + cacheKey
	return s.redis.Set(ctx, key, products, ProductCacheDuration)
}

// InvalidateProductLists invalidates all product list caches
func (s *CacheService) InvalidateProductLists(ctx context.Context) error {
	return s.redis.DeleteByPattern(ctx, ProductListPrefix+"*")
}

// ============================================================
// CATEGORY CACHING
// ============================================================

// GetCategory retrieves a category from cache
func (s *CacheService) GetCategory(ctx context.Context, categoryID uuid.UUID) (*models.Category, error) {
	key := CategoryPrefix + categoryID.String()
	
	var category models.Category
	if err := s.redis.Get(ctx, key, &category); err != nil {
		return nil, err
	}
	
	return &category, nil
}

// SetCategory stores a category in cache
func (s *CacheService) SetCategory(ctx context.Context, category *models.Category) error {
	key := CategoryPrefix + category.ID.String()
	return s.redis.Set(ctx, key, category, CategoryCacheDuration)
}

// GetCategoryTree retrieves the full category tree from cache
func (s *CacheService) GetCategoryTree(ctx context.Context) ([]*models.Category, error) {
	key := CategoryPrefix + "tree"
	
	var categories []*models.Category
	if err := s.redis.Get(ctx, key, &categories); err != nil {
		return nil, err
	}
	
	return categories, nil
}

// SetCategoryTree stores the category tree in cache
func (s *CacheService) SetCategoryTree(ctx context.Context, categories []*models.Category) error {
	key := CategoryPrefix + "tree"
	return s.redis.Set(ctx, key, categories, CategoryCacheDuration)
}

// InvalidateCategories invalidates all category caches
func (s *CacheService) InvalidateCategories(ctx context.Context) error {
	return s.redis.DeleteByPattern(ctx, CategoryPrefix+"*")
}

// ============================================================
// USER SESSION CACHING
// ============================================================

// Session represents a user session
type Session struct {
	UserID    uuid.UUID `json:"user_id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// GetSession retrieves a session from cache
func (s *CacheService) GetSession(ctx context.Context, sessionID string) (*Session, error) {
	key := SessionPrefix + sessionID
	
	var session Session
	if err := s.redis.Get(ctx, key, &session); err != nil {
		return nil, err
	}
	
	// Check if expired
	if time.Now().After(session.ExpiresAt) {
		s.redis.Delete(ctx, key)
		return nil, ErrCacheExpired
	}
	
	return &session, nil
}

// SetSession stores a session in cache
func (s *CacheService) SetSession(ctx context.Context, sessionID string, session *Session) error {
	key := SessionPrefix + sessionID
	ttl := time.Until(session.ExpiresAt)
	if ttl <= 0 {
		ttl = SessionCacheDuration
	}
	return s.redis.Set(ctx, key, session, ttl)
}

// DeleteSession removes a session from cache
func (s *CacheService) DeleteSession(ctx context.Context, sessionID string) error {
	key := SessionPrefix + sessionID
	return s.redis.Delete(ctx, key)
}

// DeleteUserSessions removes all sessions for a user (logout everywhere)
func (s *CacheService) DeleteUserSessions(ctx context.Context, userID uuid.UUID) error {
	return s.redis.DeleteByPattern(ctx, SessionPrefix+"user:"+userID.String()+":*")
}

// ============================================================
// RATE LIMITING
// ============================================================

// RateLimitResult represents a rate limit check result
type RateLimitResult struct {
	Allowed   bool  `json:"allowed"`
	Remaining int64 `json:"remaining"`
	ResetAt   int64 `json:"reset_at"`
}

// CheckRateLimit checks if a request is within rate limits
// Uses sliding window algorithm
func (s *CacheService) CheckRateLimit(ctx context.Context, identifier string, limit int64, window time.Duration) (*RateLimitResult, error) {
	key := RateLimitPrefix + identifier
	now := time.Now().UnixNano()
	windowStart := now - window.Nanoseconds()

	// Remove old entries
	s.redis.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

	// Count current entries
	count, err := s.redis.ZCount(ctx, key, fmt.Sprintf("%d", windowStart), fmt.Sprintf("%d", now))
	if err != nil {
		return nil, fmt.Errorf("failed to count rate limit: %w", err)
	}

	result := &RateLimitResult{
		Allowed:   count < limit,
		Remaining: limit - count - 1,
		ResetAt:   (now + window.Nanoseconds()) / 1e9,
	}

	if result.Remaining < 0 {
		result.Remaining = 0
	}

	if result.Allowed {
		// Add current request
		s.redis.ZAdd(ctx, key, float64(now), fmt.Sprintf("%d", now))
		s.redis.Expire(ctx, key, window)
	}

	return result, nil
}

// ============================================================
// CACHE WARMING
// ============================================================

// WarmProductCache warms the product cache with frequently accessed products
func (s *CacheService) WarmProductCache(ctx context.Context, products []*models.Product) error {
	for _, product := range products {
		if err := s.SetProduct(ctx, product); err != nil {
			return fmt.Errorf("failed to cache product %s: %w", product.ID, err)
		}
	}
	return nil
}

// ============================================================
// DISTRIBUTED LOCKING
// ============================================================

// Lock represents a distributed lock
type Lock struct {
	Key       string
	Value     string
	ExpiresAt time.Time
}

// AcquireLock tries to acquire a distributed lock
func (s *CacheService) AcquireLock(ctx context.Context, key string, ttl time.Duration) (*Lock, error) {
	lockKey := "lock:" + key
	lockValue := uuid.New().String()

	acquired, err := s.redis.SetNX(ctx, lockKey, lockValue, ttl)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire lock: %w", err)
	}

	if !acquired {
		return nil, fmt.Errorf("lock already held")
	}

	return &Lock{
		Key:       lockKey,
		Value:     lockValue,
		ExpiresAt: time.Now().Add(ttl),
	}, nil
}

// ReleaseLock releases a distributed lock
func (s *CacheService) ReleaseLock(ctx context.Context, lock *Lock) error {
	// Lua script to atomically check and delete
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`

	result, err := s.redis.Client().Eval(ctx, script, []string{s.redis.key(lock.Key)}, lock.Value).Result()
	if err != nil {
		return fmt.Errorf("failed to release lock: %w", err)
	}

	if result.(int64) == 0 {
		return fmt.Errorf("lock not held or expired")
	}

	return nil
}

// ============================================================
// CACHE STATISTICS
// ============================================================

// Stats represents cache statistics
type Stats struct {
	Hits       int64 `json:"hits"`
	Misses     int64 `json:"misses"`
	KeyCount   int64 `json:"key_count"`
	MemoryUsed int64 `json:"memory_used"`
}

// GetStats retrieves cache statistics
func (s *CacheService) GetStats(ctx context.Context) (*Stats, error) {
	info, err := s.redis.Client().Info(ctx, "stats", "memory", "keyspace").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	// Parse info string - simplified
	stats := &Stats{}
	// In production, you'd parse the info string properly
	_ = info

	return stats, nil
}

// ============================================================
// CACHE WITH FALLBACK PATTERN
// ============================================================

// GetOrSet retrieves from cache or calls the fallback function
func GetOrSet[T any](ctx context.Context, cache *CacheService, key string, ttl time.Duration, fallback func() (T, error)) (T, error) {
	var result T

	// Try cache first
	if err := cache.redis.Get(ctx, key, &result); err == nil {
		return result, nil
	}

	// Cache miss - call fallback
	result, err := fallback()
	if err != nil {
		return result, err
	}

	// Store in cache
	data, _ := json.Marshal(result)
	cache.redis.client.Set(ctx, cache.redis.key(key), data, ttl)

	return result, nil
}

