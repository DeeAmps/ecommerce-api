// Package observability - Health Checks
//
// Chapter 14: Logging & Monitoring
// ================================
// Health check endpoints

package observability

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// HealthStatus represents the health status
type HealthStatus string

const (
	HealthStatusUp       HealthStatus = "up"
	HealthStatusDown     HealthStatus = "down"
	HealthStatusDegraded HealthStatus = "degraded"
)

// ComponentHealth represents the health of a component
type ComponentHealth struct {
	Status      HealthStatus `json:"status"`
	Message     string       `json:"message,omitempty"`
	Latency     string       `json:"latency,omitempty"`
	LastChecked time.Time    `json:"last_checked"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status     HealthStatus                `json:"status"`
	Version    string                      `json:"version"`
	Uptime     string                      `json:"uptime"`
	Components map[string]*ComponentHealth `json:"components"`
}

// HealthChecker performs health checks
type HealthChecker struct {
	db        *pgxpool.Pool
	redis     *redis.Client
	version   string
	startTime time.Time
	mu        sync.RWMutex
	cache     *HealthResponse
	cacheTTL  time.Duration
	lastCheck time.Time
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(db *pgxpool.Pool, redis *redis.Client, version string) *HealthChecker {
	return &HealthChecker{
		db:        db,
		redis:     redis,
		version:   version,
		startTime: time.Now(),
		cacheTTL:  5 * time.Second,
	}
}

// Check performs all health checks
func (h *HealthChecker) Check(ctx context.Context) *HealthResponse {
	h.mu.RLock()
	if h.cache != nil && time.Since(h.lastCheck) < h.cacheTTL {
		h.mu.RUnlock()
		return h.cache
	}
	h.mu.RUnlock()

	response := &HealthResponse{
		Status:     HealthStatusUp,
		Version:    h.version,
		Uptime:     time.Since(h.startTime).String(),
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
		if component.Status == HealthStatusDegraded {
			response.Status = HealthStatusDegraded
		}
	}

	// Cache the result
	h.mu.Lock()
	h.cache = response
	h.lastCheck = time.Now()
	h.mu.Unlock()

	return response
}

// checkDatabase checks PostgreSQL health
func (h *HealthChecker) checkDatabase(ctx context.Context) *ComponentHealth {
	health := &ComponentHealth{
		Status:      HealthStatusUp,
		LastChecked: time.Now(),
	}

	start := time.Now()
	
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		health.Status = HealthStatusDown
		health.Message = err.Error()
		return health
	}

	health.Latency = time.Since(start).String()
	
	// Check connection pool stats
	stats := h.db.Stat()
	if stats.AcquiredConns() > int32(float64(stats.MaxConns())*0.8) {
		health.Status = HealthStatusDegraded
		health.Message = "High connection usage"
	}

	return health
}

// checkRedis checks Redis health
func (h *HealthChecker) checkRedis(ctx context.Context) *ComponentHealth {
	health := &ComponentHealth{
		Status:      HealthStatusUp,
		LastChecked: time.Now(),
	}

	if h.redis == nil {
		health.Status = HealthStatusDown
		health.Message = "Redis not configured"
		return health
	}

	start := time.Now()

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := h.redis.Ping(ctx).Err(); err != nil {
		health.Status = HealthStatusDown
		health.Message = err.Error()
		return health
	}

	health.Latency = time.Since(start).String()
	return health
}

// ============================================================
// HTTP HANDLERS
// ============================================================

// LivenessHandler returns a simple liveness check
// Used by Kubernetes liveness probes
func (h *HealthChecker) LivenessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "alive",
		})
	}
}

// ReadinessHandler returns a detailed health check
// Used by Kubernetes readiness probes
func (h *HealthChecker) ReadinessHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		response := h.Check(ctx)

		w.Header().Set("Content-Type", "application/json")
		
		statusCode := http.StatusOK
		if response.Status == HealthStatusDown {
			statusCode = http.StatusServiceUnavailable
		} else if response.Status == HealthStatusDegraded {
			statusCode = http.StatusOK // Still accept traffic when degraded
		}
		
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(response)
	}
}

// HealthHandler returns the full health check response
func (h *HealthChecker) HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		response := h.Check(ctx)

		w.Header().Set("Content-Type", "application/json")
		
		statusCode := http.StatusOK
		if response.Status == HealthStatusDown {
			statusCode = http.StatusServiceUnavailable
		}
		
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(response)
	}
}

