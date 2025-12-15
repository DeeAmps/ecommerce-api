// Package service provides service discovery and registry
//
// Chapter 21: Service Decomposition
// ==================================
// Service registry for microservices

package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// ServiceInfo holds information about a registered service
type ServiceInfo struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Version   string            `json:"version"`
	Address   string            `json:"address"`
	Port      int               `json:"port"`
	Protocol  string            `json:"protocol"` // "grpc" or "http"
	Metadata  map[string]string `json:"metadata"`
	Health    HealthStatus      `json:"health"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// HealthStatus represents service health
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
	HealthStatusUnknown   HealthStatus = "unknown"
)

// Endpoint returns the full endpoint address
func (s *ServiceInfo) Endpoint() string {
	return fmt.Sprintf("%s:%d", s.Address, s.Port)
}

// Registry is the interface for service registry
type Registry interface {
	// Register registers a service
	Register(ctx context.Context, info *ServiceInfo) error

	// Deregister removes a service from the registry
	Deregister(ctx context.Context, serviceID string) error

	// Discover finds services by name
	Discover(ctx context.Context, serviceName string) ([]*ServiceInfo, error)

	// Watch watches for service changes
	Watch(ctx context.Context, serviceName string) (<-chan []*ServiceInfo, error)

	// UpdateHealth updates service health status
	UpdateHealth(ctx context.Context, serviceID string, status HealthStatus) error
}

// InMemoryRegistry is a simple in-memory service registry
// Suitable for development; use Consul or etcd in production
type InMemoryRegistry struct {
	mu       sync.RWMutex
	services map[string]*ServiceInfo
	watchers map[string][]chan []*ServiceInfo
	logger   *slog.Logger
}

// NewInMemoryRegistry creates a new in-memory registry
func NewInMemoryRegistry(logger *slog.Logger) *InMemoryRegistry {
	return &InMemoryRegistry{
		services: make(map[string]*ServiceInfo),
		watchers: make(map[string][]chan []*ServiceInfo),
		logger:   logger,
	}
}

// Register registers a service
func (r *InMemoryRegistry) Register(ctx context.Context, info *ServiceInfo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	info.UpdatedAt = time.Now()
	r.services[info.ID] = info

	r.logger.Info("Service registered",
		"service_id", info.ID,
		"name", info.Name,
		"address", info.Endpoint(),
	)

	// Notify watchers
	r.notifyWatchers(info.Name)

	return nil
}

// Deregister removes a service
func (r *InMemoryRegistry) Deregister(ctx context.Context, serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	info, exists := r.services[serviceID]
	if !exists {
		return nil
	}

	delete(r.services, serviceID)

	r.logger.Info("Service deregistered", "service_id", serviceID)

	// Notify watchers
	r.notifyWatchers(info.Name)

	return nil
}

// Discover finds services by name
func (r *InMemoryRegistry) Discover(ctx context.Context, serviceName string) ([]*ServiceInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*ServiceInfo
	for _, info := range r.services {
		if info.Name == serviceName && info.Health == HealthStatusHealthy {
			result = append(result, info)
		}
	}

	return result, nil
}

// Watch watches for service changes
func (r *InMemoryRegistry) Watch(ctx context.Context, serviceName string) (<-chan []*ServiceInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	ch := make(chan []*ServiceInfo, 10)
	r.watchers[serviceName] = append(r.watchers[serviceName], ch)

	// Send initial state
	go func() {
		services, _ := r.Discover(ctx, serviceName)
		ch <- services
	}()

	// Clean up on context done
	go func() {
		<-ctx.Done()
		r.removeWatcher(serviceName, ch)
		close(ch)
	}()

	return ch, nil
}

// UpdateHealth updates service health status
func (r *InMemoryRegistry) UpdateHealth(ctx context.Context, serviceID string, status HealthStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	info, exists := r.services[serviceID]
	if !exists {
		return fmt.Errorf("service not found: %s", serviceID)
	}

	oldStatus := info.Health
	info.Health = status
	info.UpdatedAt = time.Now()

	if oldStatus != status {
		r.logger.Info("Service health changed",
			"service_id", serviceID,
			"old_status", oldStatus,
			"new_status", status,
		)
		r.notifyWatchers(info.Name)
	}

	return nil
}

// notifyWatchers notifies all watchers of a service
func (r *InMemoryRegistry) notifyWatchers(serviceName string) {
	watchers := r.watchers[serviceName]
	if len(watchers) == 0 {
		return
	}

	// Get current services
	var services []*ServiceInfo
	for _, info := range r.services {
		if info.Name == serviceName && info.Health == HealthStatusHealthy {
			services = append(services, info)
		}
	}

	// Notify watchers (non-blocking)
	for _, ch := range watchers {
		select {
		case ch <- services:
		default:
		}
	}
}

// removeWatcher removes a watcher channel
func (r *InMemoryRegistry) removeWatcher(serviceName string, ch chan []*ServiceInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()

	watchers := r.watchers[serviceName]
	for i, w := range watchers {
		if w == ch {
			r.watchers[serviceName] = append(watchers[:i], watchers[i+1:]...)
			break
		}
	}
}

// LoadBalancer provides load balancing across service instances
type LoadBalancer interface {
	Select(services []*ServiceInfo) *ServiceInfo
}

// RoundRobinBalancer implements round-robin load balancing
type RoundRobinBalancer struct {
	mu      sync.Mutex
	current map[string]int
}

// NewRoundRobinBalancer creates a new round-robin balancer
func NewRoundRobinBalancer() *RoundRobinBalancer {
	return &RoundRobinBalancer{
		current: make(map[string]int),
	}
}

// Select selects the next service instance
func (b *RoundRobinBalancer) Select(services []*ServiceInfo) *ServiceInfo {
	if len(services) == 0 {
		return nil
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	name := services[0].Name
	idx := b.current[name]
	b.current[name] = (idx + 1) % len(services)

	return services[idx%len(services)]
}

// ServiceClient helps discover and connect to services
type ServiceClient struct {
	registry Registry
	balancer LoadBalancer
	logger   *slog.Logger
}

// NewServiceClient creates a new service client
func NewServiceClient(registry Registry, balancer LoadBalancer, logger *slog.Logger) *ServiceClient {
	return &ServiceClient{
		registry: registry,
		balancer: balancer,
		logger:   logger,
	}
}

// GetEndpoint returns an endpoint for the given service
func (c *ServiceClient) GetEndpoint(ctx context.Context, serviceName string) (string, error) {
	services, err := c.registry.Discover(ctx, serviceName)
	if err != nil {
		return "", fmt.Errorf("failed to discover service: %w", err)
	}

	if len(services) == 0 {
		return "", fmt.Errorf("no healthy instances found for service: %s", serviceName)
	}

	selected := c.balancer.Select(services)
	if selected == nil {
		return "", fmt.Errorf("failed to select service instance")
	}

	return selected.Endpoint(), nil
}

