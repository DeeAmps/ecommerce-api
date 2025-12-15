// Package middleware - Rate Limiter Middleware
//
// Chapter 11: Redis Caching
// =========================
// Rate limiting using Redis sliding window

package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/yourusername/go-ecommerce/internal/cache"
	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	// Requests per window
	Limit int64
	// Time window
	Window time.Duration
	// Key generator function
	KeyFunc func(r *http.Request) string
}

// DefaultRateLimitConfig returns sensible defaults
func DefaultRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		Limit:  100,
		Window: time.Minute,
		KeyFunc: func(r *http.Request) string {
			// Use IP address as default identifier
			return GetClientIP(r)
		},
	}
}

// RateLimiter creates a rate limiting middleware
func RateLimiter(cacheService *cache.CacheService, config *RateLimitConfig) func(http.Handler) http.Handler {
	if config == nil {
		config = DefaultRateLimitConfig()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get identifier
			identifier := config.KeyFunc(r)

			// Check rate limit
			result, err := cacheService.CheckRateLimit(r.Context(), identifier, config.Limit, config.Window)
			if err != nil {
				// On error, allow the request (fail open)
				next.ServeHTTP(w, r)
				return
			}

			// Set rate limit headers
			w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(config.Limit, 10))
			w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(result.Remaining, 10))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt, 10))

			if !result.Allowed {
				w.Header().Set("Retry-After", strconv.FormatInt(result.ResetAt-time.Now().Unix(), 10))
				utils.RespondError(w, http.StatusTooManyRequests, models.ErrCodeRateLimit, "Rate limit exceeded")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// IPRateLimiter creates a rate limiter based on IP address
func IPRateLimiter(cacheService *cache.CacheService, limit int64, window time.Duration) func(http.Handler) http.Handler {
	return RateLimiter(cacheService, &RateLimitConfig{
		Limit:  limit,
		Window: window,
		KeyFunc: func(r *http.Request) string {
			return "ip:" + GetClientIP(r)
		},
	})
}

// UserRateLimiter creates a rate limiter based on user ID
func UserRateLimiter(cacheService *cache.CacheService, limit int64, window time.Duration) func(http.Handler) http.Handler {
	return RateLimiter(cacheService, &RateLimitConfig{
		Limit:  limit,
		Window: window,
		KeyFunc: func(r *http.Request) string {
			claims := GetClaimsFromContext(r.Context())
			if claims != nil {
				return "user:" + claims.UserID.String()
			}
			return "ip:" + GetClientIP(r)
		},
	})
}

// EndpointRateLimiter creates a rate limiter per endpoint
func EndpointRateLimiter(cacheService *cache.CacheService, limit int64, window time.Duration) func(http.Handler) http.Handler {
	return RateLimiter(cacheService, &RateLimitConfig{
		Limit:  limit,
		Window: window,
		KeyFunc: func(r *http.Request) string {
			return fmt.Sprintf("endpoint:%s:%s:%s", r.Method, r.URL.Path, GetClientIP(r))
		},
	})
}

// GetClientIP extracts the client IP from the request
func GetClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for proxied requests)
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// First IP in the list is the client
		return xff
	}

	// Check X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	return r.RemoteAddr
}

