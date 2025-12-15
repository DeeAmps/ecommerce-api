// Package di - Dependency Injection Container
//
// Chapter 17: Modular Architecture
// ================================
// Wire-inspired dependency injection

package di

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/yourusername/go-ecommerce/internal/config"
	moduleUser "github.com/yourusername/go-ecommerce/internal/modules/user"
	"github.com/yourusername/go-ecommerce/internal/observability"
)

// Container holds all application dependencies
type Container struct {
	Config  *config.Config
	Logger  *observability.Logger
	Metrics *observability.Metrics
	DB      *pgxpool.Pool
	Redis   *redis.Client

	// Modules
	UserModule *moduleUser.Module

	// Health checker
	HealthChecker *observability.HealthChecker
}

// NewContainer creates a new dependency injection container
func NewContainer(
	cfg *config.Config,
	db *pgxpool.Pool,
	redisClient *redis.Client,
) *Container {
	// Create logger
	logger := observability.NewLogger(&cfg.Logging)

	// Create metrics
	metrics := observability.NewMetrics("ecommerce")

	// Create health checker
	healthChecker := observability.NewHealthChecker(db, redisClient, cfg.App.Version)

	// Create user module
	userModule := moduleUser.NewModule(&moduleUser.Config{
		DB:     db,
		Logger: logger,
	})

	return &Container{
		Config:        cfg,
		Logger:        logger,
		Metrics:       metrics,
		DB:            db,
		Redis:         redisClient,
		UserModule:    userModule,
		HealthChecker: healthChecker,
	}
}

// Close closes all container resources
func (c *Container) Close() {
	if c.DB != nil {
		c.DB.Close()
	}
	if c.Redis != nil {
		c.Redis.Close()
	}
}

