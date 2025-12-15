// Package database handles all database connections and operations
//
// Chapter 2: Database Connection with pgx
// =======================================
// pgx is the fastest PostgreSQL driver for Go
// It provides connection pooling out of the box

package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"github.com/yourusername/go-ecommerce/internal/config"
)

// Pool is the global database connection pool
// Using a pool is essential for handling concurrent requests efficiently
var Pool *pgxpool.Pool

// Connect establishes a connection pool to PostgreSQL
// It returns the pool and any error that occurred
func Connect(cfg *config.DatabaseConfig) (*pgxpool.Pool, error) {
	// ====================
	// STEP 1: Build Connection String
	// ====================
	// PostgreSQL connection string format:
	// postgres://user:password@host:port/database?options
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.SSLMode,
	)

	// ====================
	// STEP 2: Parse and Configure Pool
	// ====================
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database config: %w", err)
	}

	// Configure connection pool settings
	// These settings are crucial for performance and stability

	// MaxConns: Maximum number of connections in the pool
	// Rule of thumb: (CPU cores × 2) + effective_spindle_count
	// For SSDs, spindle_count is typically 1
	poolConfig.MaxConns = int32(cfg.MaxOpenConns)

	// MinConns: Minimum number of connections to keep open
	// Helps reduce latency for burst traffic
	poolConfig.MinConns = int32(cfg.MaxIdleConns)

	// MaxConnLifetime: Maximum time a connection can be reused
	// Helps handle database failovers and load balancer timeouts
	poolConfig.MaxConnLifetime = cfg.ConnMaxLifetime

	// MaxConnIdleTime: Maximum time a connection can be idle
	// Reduces resource usage during low traffic periods
	poolConfig.MaxConnIdleTime = 5 * time.Minute

	// HealthCheckPeriod: How often to check connection health
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	// ====================
	// STEP 3: Create Connection Pool
	// ====================
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// ====================
	// STEP 4: Verify Connection
	// ====================
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	// Log successful connection
	log.Info().
		Str("host", cfg.Host).
		Int("port", cfg.Port).
		Str("database", cfg.DBName).
		Int32("max_conns", poolConfig.MaxConns).
		Int32("min_conns", poolConfig.MinConns).
		Msg("✅ Connected to PostgreSQL")

	// Store in global variable for easy access
	Pool = pool

	return pool, nil
}

// Close gracefully closes the database connection pool
// Should be called during application shutdown
func Close() {
	if Pool != nil {
		Pool.Close()
		log.Info().Msg("Database connection pool closed")
	}
}

// HealthCheck verifies the database connection is healthy
func HealthCheck(ctx context.Context) error {
	if Pool == nil {
		return fmt.Errorf("database pool not initialized")
	}

	// Set a timeout for the health check
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Simple query to verify connection
	var result int
	err := Pool.QueryRow(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	return nil
}

// Stats returns the current connection pool statistics
// Useful for monitoring and debugging
type PoolStats struct {
	TotalConns     int32 `json:"total_conns"`
	AcquiredConns  int32 `json:"acquired_conns"`
	IdleConns      int32 `json:"idle_conns"`
	ConstructingConns int32 `json:"constructing_conns"`
	MaxConns       int32 `json:"max_conns"`
}

func Stats() *PoolStats {
	if Pool == nil {
		return nil
	}

	stat := Pool.Stat()
	return &PoolStats{
		TotalConns:     stat.TotalConns(),
		AcquiredConns:  stat.AcquiredConns(),
		IdleConns:      stat.IdleConns(),
		ConstructingConns: stat.ConstructingConns(),
		MaxConns:       stat.MaxConns(),
	}
}

// ExecWithRetry executes a query with automatic retry on transient errors
// This is useful for handling temporary network issues
func ExecWithRetry(ctx context.Context, sql string, args ...interface{}) error {
	var lastErr error
	maxRetries := 3
	baseDelay := 100 * time.Millisecond

	for attempt := 0; attempt < maxRetries; attempt++ {
		_, err := Pool.Exec(ctx, sql, args...)
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if error is retryable
		if !isRetryableError(err) {
			return err
		}

		// Exponential backoff
		delay := baseDelay * time.Duration(1<<uint(attempt))
		log.Warn().
			Err(err).
			Int("attempt", attempt+1).
			Dur("delay", delay).
			Msg("Retrying database operation")

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}

	return fmt.Errorf("max retries exceeded: %w", lastErr)
}

// isRetryableError determines if an error is transient and can be retried
func isRetryableError(err error) bool {
	// Add specific error checks here
	// For now, we don't retry any errors
	// In production, you'd check for connection errors, deadlocks, etc.
	return false
}

