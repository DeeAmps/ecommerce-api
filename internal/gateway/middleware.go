// Package gateway - Gateway Middleware
//
// Chapter 19: API Gateway Pattern
// ===============================
// Gateway-level middleware

package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"log/slog"
)

// RequestTransformer transforms incoming requests
type RequestTransformer struct {
	logger *slog.Logger
}

// NewRequestTransformer creates a new request transformer
func NewRequestTransformer(logger *slog.Logger) *RequestTransformer {
	return &RequestTransformer{logger: logger}
}

// TransformMiddleware transforms requests based on rules
func (rt *RequestTransformer) TransformMiddleware(rules []TransformRule) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for _, rule := range rules {
				r = rule.Apply(r)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// TransformRule represents a transformation rule
type TransformRule interface {
	Apply(r *http.Request) *http.Request
}

// AddHeaderRule adds a header to the request
type AddHeaderRule struct {
	Key   string
	Value string
}

func (rule AddHeaderRule) Apply(r *http.Request) *http.Request {
	r.Header.Set(rule.Key, rule.Value)
	return r
}

// RemoveHeaderRule removes a header from the request
type RemoveHeaderRule struct {
	Key string
}

func (rule RemoveHeaderRule) Apply(r *http.Request) *http.Request {
	r.Header.Del(rule.Key)
	return r
}

// RewritePathRule rewrites the request path
type RewritePathRule struct {
	From string
	To   string
}

func (rule RewritePathRule) Apply(r *http.Request) *http.Request {
	r.URL.Path = strings.Replace(r.URL.Path, rule.From, rule.To, 1)
	return r
}

// ============================================================
// CIRCUIT BREAKER
// ============================================================

// CircuitState represents the circuit breaker state
type CircuitState int

const (
	CircuitClosed CircuitState = iota
	CircuitOpen
	CircuitHalfOpen
)

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	name          string
	maxFailures   int
	timeout       time.Duration
	failures      int
	lastFailure   time.Time
	state         CircuitState
	logger        *slog.Logger
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(name string, maxFailures int, timeout time.Duration, logger *slog.Logger) *CircuitBreaker {
	return &CircuitBreaker{
		name:        name,
		maxFailures: maxFailures,
		timeout:     timeout,
		state:       CircuitClosed,
		logger:      logger,
	}
}

// Allow checks if the request is allowed
func (cb *CircuitBreaker) Allow() bool {
	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitOpen:
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.state = CircuitHalfOpen
			cb.logger.Info("Circuit half-open", "name", cb.name)
			return true
		}
		return false
	case CircuitHalfOpen:
		return true
	}
	return false
}

// RecordSuccess records a successful request
func (cb *CircuitBreaker) RecordSuccess() {
	cb.failures = 0
	if cb.state == CircuitHalfOpen {
		cb.state = CircuitClosed
		cb.logger.Info("Circuit closed", "name", cb.name)
	}
}

// RecordFailure records a failed request
func (cb *CircuitBreaker) RecordFailure() {
	cb.failures++
	cb.lastFailure = time.Now()

	if cb.failures >= cb.maxFailures {
		cb.state = CircuitOpen
		cb.logger.Warn("Circuit opened", "name", cb.name, "failures", cb.failures)
	}
}

// CircuitBreakerMiddleware wraps handlers with circuit breaker
func CircuitBreakerMiddleware(cb *CircuitBreaker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !cb.Allow() {
				http.Error(w, "Service unavailable (circuit open)", http.StatusServiceUnavailable)
				return
			}

			// Wrap response writer to capture status
			wrapped := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(wrapped, r)

			if wrapped.statusCode >= 500 {
				cb.RecordFailure()
			} else {
				cb.RecordSuccess()
			}
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.statusCode = code
	sr.ResponseWriter.WriteHeader(code)
}

// ============================================================
// REQUEST TIMEOUT
// ============================================================

// TimeoutMiddleware adds timeout to requests
func TimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			done := make(chan struct{})
			go func() {
				next.ServeHTTP(w, r.WithContext(ctx))
				close(done)
			}()

			select {
			case <-done:
				return
			case <-ctx.Done():
				http.Error(w, "Request timeout", http.StatusGatewayTimeout)
			}
		})
	}
}

// ============================================================
// RESPONSE CACHING
// ============================================================

// CacheConfig holds cache configuration
type CacheConfig struct {
	TTL          time.Duration
	MaxSize      int
	CacheControl string
}

// ResponseCache caches responses
type ResponseCache struct {
	cache  map[string]*cachedResponse
	config *CacheConfig
}

type cachedResponse struct {
	body       []byte
	headers    http.Header
	statusCode int
	cachedAt   time.Time
}

// NewResponseCache creates a new response cache
func NewResponseCache(config *CacheConfig) *ResponseCache {
	return &ResponseCache{
		cache:  make(map[string]*cachedResponse),
		config: config,
	}
}

// CacheMiddleware caches GET responses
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
				if time.Since(cached.cachedAt) < rc.config.TTL {
					// Serve from cache
					for key, values := range cached.headers {
						for _, value := range values {
							w.Header().Add(key, value)
						}
					}
					w.Header().Set("X-Cache", "HIT")
					w.WriteHeader(cached.statusCode)
					w.Write(cached.body)
					return
				}
				// Expired, remove from cache
				delete(rc.cache, cacheKey)
			}

			// Capture response
			recorder := &responseRecorder{
				ResponseWriter: w,
				body:           make([]byte, 0),
			}

			next.ServeHTTP(recorder, r)

			// Cache successful responses
			if recorder.statusCode >= 200 && recorder.statusCode < 300 {
				rc.cache[cacheKey] = &cachedResponse{
					body:       recorder.body,
					headers:    recorder.Header().Clone(),
					statusCode: recorder.statusCode,
					cachedAt:   time.Now(),
				}
			}

			w.Header().Set("X-Cache", "MISS")
		})
	}
}

type responseRecorder struct {
	http.ResponseWriter
	body       []byte
	statusCode int
}

func (rr *responseRecorder) Write(b []byte) (int, error) {
	rr.body = append(rr.body, b...)
	return rr.ResponseWriter.Write(b)
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

// ============================================================
// API VERSIONING
// ============================================================

// VersionConfig holds versioning configuration
type VersionConfig struct {
	DefaultVersion string
	Versions       []string
	HeaderName     string
	QueryParam     string
}

// VersionMiddleware handles API versioning
func VersionMiddleware(config *VersionConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			version := config.DefaultVersion

			// Check header
			if v := r.Header.Get(config.HeaderName); v != "" {
				version = v
			}

			// Check query param
			if v := r.URL.Query().Get(config.QueryParam); v != "" {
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

			// Validate version
			valid := false
			for _, v := range config.Versions {
				if v == version {
					valid = true
					break
				}
			}

			if !valid {
				http.Error(w, "Invalid API version", http.StatusBadRequest)
				return
			}

			// Add version to context
			ctx := context.WithValue(r.Context(), "api_version", version)
			w.Header().Set("X-API-Version", version)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ============================================================
// QUOTA MANAGEMENT
// ============================================================

// QuotaConfig holds quota configuration
type QuotaConfig struct {
	Limit  int
	Window time.Duration
}

// QuotaManager manages API quotas
type QuotaManager struct {
	quotas map[string]*quota
	config *QuotaConfig
}

type quota struct {
	count     int
	resetAt   time.Time
}

// NewQuotaManager creates a new quota manager
func NewQuotaManager(config *QuotaConfig) *QuotaManager {
	return &QuotaManager{
		quotas: make(map[string]*quota),
		config: config,
	}
}

// QuotaMiddleware enforces API quotas
func (qm *QuotaManager) QuotaMiddleware(keyFunc func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := keyFunc(r)

			q, ok := qm.quotas[key]
			if !ok || time.Now().After(q.resetAt) {
				q = &quota{
					count:   0,
					resetAt: time.Now().Add(qm.config.Window),
				}
				qm.quotas[key] = q
			}

			// Check quota
			if q.count >= qm.config.Limit {
				w.Header().Set("X-RateLimit-Limit", strconv.Itoa(qm.config.Limit))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(q.resetAt.Unix(), 10))

				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]string{
					"error": "Quota exceeded",
				})
				return
			}

			q.count++

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(qm.config.Limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(qm.config.Limit-q.count))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(q.resetAt.Unix(), 10))

			next.ServeHTTP(w, r)
		})
	}
}

