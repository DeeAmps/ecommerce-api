// Package observability - Advanced Health Checks
//
// Chapter 29: Production Monitoring
// ==================================
// Enhanced health checks with dependency tracking

package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"
)

// DependencyChecker is a function that checks a dependency
type DependencyChecker func(ctx context.Context) *DependencyHealth

// DependencyHealth represents detailed health of a dependency
type DependencyHealth struct {
	Name        string            `json:"name"`
	Status      HealthStatus      `json:"status"`
	Latency     time.Duration     `json:"latency_ms"`
	Message     string            `json:"message,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
	LastChecked time.Time         `json:"last_checked"`
	Critical    bool              `json:"critical"`
}

// AdvancedHealthResponse is a detailed health check response
type AdvancedHealthResponse struct {
	Status       HealthStatus         `json:"status"`
	Version      string               `json:"version"`
	GitCommit    string               `json:"git_commit,omitempty"`
	BuildTime    string               `json:"build_time,omitempty"`
	GoVersion    string               `json:"go_version"`
	Uptime       string               `json:"uptime"`
	UptimeSeconds float64             `json:"uptime_seconds"`
	Timestamp    time.Time            `json:"timestamp"`
	Dependencies []*DependencyHealth  `json:"dependencies"`
	System       *SystemHealth        `json:"system"`
}

// SystemHealth contains system-level health info
type SystemHealth struct {
	NumGoroutines int     `json:"num_goroutines"`
	NumCPU        int     `json:"num_cpu"`
	MemoryAlloc   uint64  `json:"memory_alloc_bytes"`
	MemoryTotal   uint64  `json:"memory_total_bytes"`
	MemorySys     uint64  `json:"memory_sys_bytes"`
	GCPauseNs     uint64  `json:"gc_pause_ns"`
	NumGC         uint32  `json:"num_gc"`
}

// AdvancedHealthChecker performs comprehensive health checks
type AdvancedHealthChecker struct {
	dependencies map[string]DependencyChecker
	version      string
	gitCommit    string
	buildTime    string
	startTime    time.Time
	
	mu           sync.RWMutex
	cache        *AdvancedHealthResponse
	cacheTTL     time.Duration
	lastCheck    time.Time
	
	// Metrics
	checkDuration *MetricRecorder
}

// MetricRecorder records check durations
type MetricRecorder struct {
	mu       sync.Mutex
	samples  []time.Duration
	maxSize  int
}

// NewMetricRecorder creates a new metric recorder
func NewMetricRecorder(maxSize int) *MetricRecorder {
	return &MetricRecorder{
		samples: make([]time.Duration, 0, maxSize),
		maxSize: maxSize,
	}
}

// Record records a duration
func (r *MetricRecorder) Record(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if len(r.samples) >= r.maxSize {
		r.samples = r.samples[1:]
	}
	r.samples = append(r.samples, d)
}

// Average returns the average duration
func (r *MetricRecorder) Average() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if len(r.samples) == 0 {
		return 0
	}
	
	var total time.Duration
	for _, s := range r.samples {
		total += s
	}
	return total / time.Duration(len(r.samples))
}

// NewAdvancedHealthChecker creates an advanced health checker
func NewAdvancedHealthChecker(version, gitCommit, buildTime string) *AdvancedHealthChecker {
	return &AdvancedHealthChecker{
		dependencies:  make(map[string]DependencyChecker),
		version:       version,
		gitCommit:     gitCommit,
		buildTime:     buildTime,
		startTime:     time.Now(),
		cacheTTL:      3 * time.Second,
		checkDuration: NewMetricRecorder(100),
	}
}

// RegisterDependency registers a dependency checker
func (h *AdvancedHealthChecker) RegisterDependency(name string, checker DependencyChecker) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.dependencies[name] = checker
}

// Check performs all health checks
func (h *AdvancedHealthChecker) Check(ctx context.Context) *AdvancedHealthResponse {
	h.mu.RLock()
	if h.cache != nil && time.Since(h.lastCheck) < h.cacheTTL {
		h.mu.RUnlock()
		return h.cache
	}
	h.mu.RUnlock()
	
	start := time.Now()
	
	response := &AdvancedHealthResponse{
		Status:        HealthStatusUp,
		Version:       h.version,
		GitCommit:     h.gitCommit,
		BuildTime:     h.buildTime,
		GoVersion:     runtime.Version(),
		Uptime:        time.Since(h.startTime).String(),
		UptimeSeconds: time.Since(h.startTime).Seconds(),
		Timestamp:     time.Now(),
		Dependencies:  make([]*DependencyHealth, 0),
		System:        h.getSystemHealth(),
	}
	
	// Check dependencies concurrently
	var wg sync.WaitGroup
	depChan := make(chan *DependencyHealth, len(h.dependencies))
	
	h.mu.RLock()
	for name, checker := range h.dependencies {
		wg.Add(1)
		go func(n string, c DependencyChecker) {
			defer wg.Done()
			
			checkCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			
			depHealth := c(checkCtx)
			depHealth.Name = n
			depChan <- depHealth
		}(name, checker)
	}
	h.mu.RUnlock()
	
	go func() {
		wg.Wait()
		close(depChan)
	}()
	
	// Collect results
	hasCriticalFailure := false
	hasDegraded := false
	
	for dep := range depChan {
		response.Dependencies = append(response.Dependencies, dep)
		
		if dep.Status == HealthStatusDown && dep.Critical {
			hasCriticalFailure = true
		} else if dep.Status == HealthStatusDegraded {
			hasDegraded = true
		}
	}
	
	// Determine overall status
	if hasCriticalFailure {
		response.Status = HealthStatusDown
	} else if hasDegraded {
		response.Status = HealthStatusDegraded
	}
	
	// Record check duration
	h.checkDuration.Record(time.Since(start))
	
	// Cache result
	h.mu.Lock()
	h.cache = response
	h.lastCheck = time.Now()
	h.mu.Unlock()
	
	return response
}

// getSystemHealth gets system health metrics
func (h *AdvancedHealthChecker) getSystemHealth() *SystemHealth {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	
	return &SystemHealth{
		NumGoroutines: runtime.NumGoroutine(),
		NumCPU:        runtime.NumCPU(),
		MemoryAlloc:   memStats.Alloc,
		MemoryTotal:   memStats.TotalAlloc,
		MemorySys:     memStats.Sys,
		GCPauseNs:     memStats.PauseNs[(memStats.NumGC+255)%256],
		NumGC:         memStats.NumGC,
	}
}

// ============================================================
// HTTP HANDLERS
// ============================================================

// HealthHandler returns the full health check
func (h *AdvancedHealthChecker) HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response := h.Check(r.Context())
		
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		
		statusCode := http.StatusOK
		if response.Status == HealthStatusDown {
			statusCode = http.StatusServiceUnavailable
		}
		
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(response)
	}
}

// LiveHandler returns a minimal liveness check
func (h *AdvancedHealthChecker) LiveHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    "alive",
			"timestamp": time.Now(),
		})
	}
}

// ReadyHandler returns readiness status
func (h *AdvancedHealthChecker) ReadyHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response := h.Check(r.Context())
		
		w.Header().Set("Content-Type", "application/json")
		
		if response.Status == HealthStatusDown {
			w.WriteHeader(http.StatusServiceUnavailable)
		} else {
			w.WriteHeader(http.StatusOK)
		}
		
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    response.Status,
			"timestamp": time.Now(),
		})
	}
}

// ============================================================
// COMMON DEPENDENCY CHECKERS
// ============================================================

// PostgresChecker creates a PostgreSQL health checker
func PostgresChecker(pingFunc func(context.Context) error, statsFunc func() (int32, int32)) DependencyChecker {
	return func(ctx context.Context) *DependencyHealth {
		health := &DependencyHealth{
			Status:      HealthStatusUp,
			LastChecked: time.Now(),
			Critical:    true,
			Details:     make(map[string]string),
		}
		
		start := time.Now()
		
		if err := pingFunc(ctx); err != nil {
			health.Status = HealthStatusDown
			health.Message = fmt.Sprintf("ping failed: %v", err)
			return health
		}
		
		health.Latency = time.Since(start)
		
		// Check connection pool
		if statsFunc != nil {
			acquired, max := statsFunc()
			health.Details["acquired_connections"] = fmt.Sprintf("%d", acquired)
			health.Details["max_connections"] = fmt.Sprintf("%d", max)
			
			usage := float64(acquired) / float64(max)
			if usage > 0.9 {
				health.Status = HealthStatusDegraded
				health.Message = fmt.Sprintf("high connection usage: %.1f%%", usage*100)
			} else if usage > 0.8 {
				health.Details["warning"] = fmt.Sprintf("connection usage at %.1f%%", usage*100)
			}
		}
		
		return health
	}
}

// RedisChecker creates a Redis health checker
func RedisChecker(pingFunc func(context.Context) error, infoFunc func(context.Context) (map[string]string, error)) DependencyChecker {
	return func(ctx context.Context) *DependencyHealth {
		health := &DependencyHealth{
			Status:      HealthStatusUp,
			LastChecked: time.Now(),
			Critical:    false, // Redis may be optional
			Details:     make(map[string]string),
		}
		
		start := time.Now()
		
		if err := pingFunc(ctx); err != nil {
			health.Status = HealthStatusDown
			health.Message = fmt.Sprintf("ping failed: %v", err)
			return health
		}
		
		health.Latency = time.Since(start)
		
		// Get Redis info
		if infoFunc != nil {
			if info, err := infoFunc(ctx); err == nil {
				if mem, ok := info["used_memory_human"]; ok {
					health.Details["used_memory"] = mem
				}
				if clients, ok := info["connected_clients"]; ok {
					health.Details["connected_clients"] = clients
				}
			}
		}
		
		return health
	}
}

// HTTPChecker creates an HTTP endpoint health checker
func HTTPChecker(url string, timeout time.Duration) DependencyChecker {
	return func(ctx context.Context) *DependencyHealth {
		health := &DependencyHealth{
			Status:      HealthStatusUp,
			LastChecked: time.Now(),
			Critical:    false,
			Details:     map[string]string{"url": url},
		}
		
		client := &http.Client{Timeout: timeout}
		
		start := time.Now()
		
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			health.Status = HealthStatusDown
			health.Message = fmt.Sprintf("request creation failed: %v", err)
			return health
		}
		
		resp, err := client.Do(req)
		if err != nil {
			health.Status = HealthStatusDown
			health.Message = fmt.Sprintf("request failed: %v", err)
			return health
		}
		defer resp.Body.Close()
		
		health.Latency = time.Since(start)
		health.Details["status_code"] = fmt.Sprintf("%d", resp.StatusCode)
		
		if resp.StatusCode >= 500 {
			health.Status = HealthStatusDown
			health.Message = fmt.Sprintf("unhealthy status code: %d", resp.StatusCode)
		} else if resp.StatusCode >= 400 {
			health.Status = HealthStatusDegraded
			health.Message = fmt.Sprintf("degraded status code: %d", resp.StatusCode)
		}
		
		return health
	}
}

// MessageQueueChecker creates a message queue health checker
func MessageQueueChecker(pingFunc func(context.Context) error, queueLengthFunc func(context.Context) (int64, error)) DependencyChecker {
	return func(ctx context.Context) *DependencyHealth {
		health := &DependencyHealth{
			Status:      HealthStatusUp,
			LastChecked: time.Now(),
			Critical:    true,
			Details:     make(map[string]string),
		}
		
		start := time.Now()
		
		if err := pingFunc(ctx); err != nil {
			health.Status = HealthStatusDown
			health.Message = fmt.Sprintf("connection failed: %v", err)
			return health
		}
		
		health.Latency = time.Since(start)
		
		// Check queue length
		if queueLengthFunc != nil {
			if length, err := queueLengthFunc(ctx); err == nil {
				health.Details["queue_length"] = fmt.Sprintf("%d", length)
				
				// Warn if queue is building up
				if length > 10000 {
					health.Status = HealthStatusDegraded
					health.Message = fmt.Sprintf("queue backlog: %d messages", length)
				}
			}
		}
		
		return health
	}
}

