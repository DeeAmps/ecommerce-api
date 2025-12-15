// Package gateway - API Gateway Router
//
// Chapter 19: API Gateway Pattern
// ===============================
// Central routing and request handling

package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"log/slog"
)

// ServiceConfig represents a backend service configuration
type ServiceConfig struct {
	Name        string            `json:"name"`
	BaseURL     string            `json:"base_url"`
	Timeout     time.Duration     `json:"timeout"`
	RetryCount  int               `json:"retry_count"`
	HealthPath  string            `json:"health_path"`
	Headers     map[string]string `json:"headers"`
	StripPrefix string            `json:"strip_prefix"`
}

// RouteConfig represents a route configuration
type RouteConfig struct {
	Path        string   `json:"path"`
	Methods     []string `json:"methods"`
	ServiceName string   `json:"service_name"`
	TargetPath  string   `json:"target_path"`
	RateLimit   int      `json:"rate_limit"`
	Auth        bool     `json:"auth"`
	Roles       []string `json:"roles,omitempty"`
}

// Gateway is the API gateway
type Gateway struct {
	services     map[string]*ServiceConfig
	routes       []*RouteConfig
	proxies      map[string]*httputil.ReverseProxy
	healthStatus map[string]bool
	logger       *slog.Logger
	mu           sync.RWMutex
}

// NewGateway creates a new API gateway
func NewGateway(logger *slog.Logger) *Gateway {
	return &Gateway{
		services:     make(map[string]*ServiceConfig),
		routes:       make([]*RouteConfig, 0),
		proxies:      make(map[string]*httputil.ReverseProxy),
		healthStatus: make(map[string]bool),
		logger:       logger,
	}
}

// RegisterService registers a backend service
func (g *Gateway) RegisterService(cfg *ServiceConfig) error {
	target, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return fmt.Errorf("invalid service URL: %w", err)
	}

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(target)

	// Customize director
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		// Add custom headers
		for key, value := range cfg.Headers {
			req.Header.Set(key, value)
		}

		// Strip prefix if configured
		if cfg.StripPrefix != "" {
			req.URL.Path = strings.TrimPrefix(req.URL.Path, cfg.StripPrefix)
		}
	}

	// Add error handler
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		g.logger.Error("Proxy error",
			"service", cfg.Name,
			"error", err,
			"path", r.URL.Path,
		)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
	}

	g.mu.Lock()
	g.services[cfg.Name] = cfg
	g.proxies[cfg.Name] = proxy
	g.healthStatus[cfg.Name] = true
	g.mu.Unlock()

	g.logger.Info("Service registered",
		"name", cfg.Name,
		"url", cfg.BaseURL,
	)

	return nil
}

// RegisterRoute registers a route
func (g *Gateway) RegisterRoute(cfg *RouteConfig) {
	g.mu.Lock()
	g.routes = append(g.routes, cfg)
	g.mu.Unlock()

	g.logger.Info("Route registered",
		"path", cfg.Path,
		"service", cfg.ServiceName,
	)
}

// BuildRouter builds the chi router with all routes
func (g *Gateway) BuildRouter() *chi.Mux {
	r := chi.NewRouter()

	g.mu.RLock()
	defer g.mu.RUnlock()

	for _, route := range g.routes {
		proxy := g.proxies[route.ServiceName]
		if proxy == nil {
			g.logger.Warn("No proxy for service", "service", route.ServiceName)
			continue
		}

		handler := g.createHandler(route, proxy)

		// Register for each method
		for _, method := range route.Methods {
			switch method {
			case "GET":
				r.Get(route.Path, handler)
			case "POST":
				r.Post(route.Path, handler)
			case "PUT":
				r.Put(route.Path, handler)
			case "PATCH":
				r.Patch(route.Path, handler)
			case "DELETE":
				r.Delete(route.Path, handler)
			}
		}
	}

	// Add gateway health endpoint
	r.Get("/gateway/health", g.healthHandler)
	r.Get("/gateway/services", g.servicesHandler)

	return r
}

// createHandler creates a handler for a route
func (g *Gateway) createHandler(route *RouteConfig, proxy *httputil.ReverseProxy) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check service health
		g.mu.RLock()
		healthy := g.healthStatus[route.ServiceName]
		g.mu.RUnlock()

		if !healthy {
			http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
			return
		}

		// Modify target path if needed
		if route.TargetPath != "" {
			r.URL.Path = route.TargetPath
		}

		// Forward request
		proxy.ServeHTTP(w, r)
	}
}

// healthHandler returns gateway health
func (g *Gateway) healthHandler(w http.ResponseWriter, r *http.Request) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	response := map[string]interface{}{
		"status":   "up",
		"services": g.healthStatus,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// servicesHandler returns registered services
func (g *Gateway) servicesHandler(w http.ResponseWriter, r *http.Request) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	services := make([]map[string]interface{}, 0)
	for name, cfg := range g.services {
		services = append(services, map[string]interface{}{
			"name":    name,
			"url":     cfg.BaseURL,
			"healthy": g.healthStatus[name],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services)
}

// ============================================================
// HEALTH CHECKING
// ============================================================

// StartHealthChecker starts background health checking
func (g *Gateway) StartHealthChecker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return
			case <-ticker.C:
				g.checkServicesHealth(ctx)
			}
		}
	}()
}

// checkServicesHealth checks health of all services
func (g *Gateway) checkServicesHealth(ctx context.Context) {
	g.mu.RLock()
	services := make([]*ServiceConfig, 0, len(g.services))
	for _, cfg := range g.services {
		services = append(services, cfg)
	}
	g.mu.RUnlock()

	for _, cfg := range services {
		healthy := g.checkServiceHealth(ctx, cfg)

		g.mu.Lock()
		g.healthStatus[cfg.Name] = healthy
		g.mu.Unlock()

		if !healthy {
			g.logger.Warn("Service unhealthy", "service", cfg.Name)
		}
	}
}

// checkServiceHealth checks health of a single service
func (g *Gateway) checkServiceHealth(ctx context.Context, cfg *ServiceConfig) bool {
	if cfg.HealthPath == "" {
		return true // No health check configured
	}

	healthURL := cfg.BaseURL + cfg.HealthPath

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", healthURL, nil)
	if err != nil {
		return false
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

// ============================================================
// REQUEST AGGREGATION
// ============================================================

// AggregateRequest represents an aggregation request
type AggregateRequest struct {
	Requests []SubRequest `json:"requests"`
}

// SubRequest represents a sub-request in an aggregation
type SubRequest struct {
	ID      string            `json:"id"`
	Service string            `json:"service"`
	Path    string            `json:"path"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    json.RawMessage   `json:"body,omitempty"`
}

// AggregateResponse represents an aggregation response
type AggregateResponse struct {
	Responses map[string]SubResponse `json:"responses"`
}

// SubResponse represents a sub-response
type SubResponse struct {
	Status  int             `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    json.RawMessage `json:"body,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// HandleAggregate handles aggregated requests
func (g *Gateway) HandleAggregate(w http.ResponseWriter, r *http.Request) {
	var aggReq AggregateRequest
	if err := json.NewDecoder(r.Body).Decode(&aggReq); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	responses := make(map[string]SubResponse)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, subReq := range aggReq.Requests {
		wg.Add(1)
		go func(req SubRequest) {
			defer wg.Done()

			resp := g.executeSubRequest(r.Context(), req)

			mu.Lock()
			responses[req.ID] = resp
			mu.Unlock()
		}(subReq)
	}

	wg.Wait()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AggregateResponse{Responses: responses})
}

// executeSubRequest executes a single sub-request
func (g *Gateway) executeSubRequest(ctx context.Context, req SubRequest) SubResponse {
	g.mu.RLock()
	cfg, ok := g.services[req.Service]
	g.mu.RUnlock()

	if !ok {
		return SubResponse{
			Status: http.StatusNotFound,
			Error:  "Service not found",
		}
	}

	targetURL := cfg.BaseURL + req.Path

	var body io.Reader
	if req.Body != nil {
		body = strings.NewReader(string(req.Body))
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.Method, targetURL, body)
	if err != nil {
		return SubResponse{
			Status: http.StatusInternalServerError,
			Error:  err.Error(),
		}
	}

	// Add headers
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return SubResponse{
			Status: http.StatusServiceUnavailable,
			Error:  err.Error(),
		}
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	return SubResponse{
		Status: resp.StatusCode,
		Body:   respBody,
	}
}

