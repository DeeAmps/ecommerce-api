// Package integration - Integration Test Setup
//
// Chapter 10: Testing Strategies
// ==============================
// Test container setup for integration tests using testcontainers-go

package integration

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestDB holds the test database connection
var TestDB *pgxpool.Pool

// PostgresContainer holds the container reference
var PostgresContainer testcontainers.Container

// TestMain sets up the test environment
func TestMain(m *testing.M) {
	ctx := context.Background()

	// Start PostgreSQL container
	container, db, err := SetupPostgresContainer(ctx)
	if err != nil {
		log.Fatalf("Failed to setup test container: %v", err)
	}

	TestDB = db
	PostgresContainer = container

	// Run migrations
	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Run tests
	code := m.Run()

	// Cleanup
	if container != nil {
		container.Terminate(ctx)
	}

	os.Exit(code)
}

// SetupPostgresContainer creates a PostgreSQL container for testing
func SetupPostgresContainer(ctx context.Context) (testcontainers.Container, *pgxpool.Pool, error) {
	req := testcontainers.ContainerRequest{
		Image:        "postgres:15-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "ecommerce_test",
		},
		WaitingFor: wait.ForAll(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60 * time.Second),
			wait.ForListeningPort("5432/tcp"),
		),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start container: %w", err)
	}

	// Get connection details
	host, err := container.Host(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get container host: %w", err)
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get container port: %w", err)
	}

	// Create connection string
	dsn := fmt.Sprintf("postgres://test:test@%s:%s/ecommerce_test?sslmode=disable", host, port.Port())

	// Wait for database to be ready
	time.Sleep(2 * time.Second)

	// Connect to database
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Ping database
	if err := db.Ping(ctx); err != nil {
		return nil, nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return container, db, nil
}

// runMigrations runs database migrations for testing
func runMigrations(db *pgxpool.Pool) error {
	ctx := context.Background()

	// Create tables for testing
	migrations := []string{
		// Users table
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			first_name VARCHAR(100) NOT NULL,
			last_name VARCHAR(100) NOT NULL,
			phone VARCHAR(20),
			role VARCHAR(20) DEFAULT 'customer',
			email_verified BOOLEAN DEFAULT FALSE,
			is_active BOOLEAN DEFAULT TRUE,
			last_login_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		// Categories table
		`CREATE TABLE IF NOT EXISTS categories (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			parent_id UUID REFERENCES categories(id),
			name VARCHAR(255) NOT NULL,
			slug VARCHAR(255) UNIQUE NOT NULL,
			description TEXT,
			image_url VARCHAR(255),
			is_active BOOLEAN DEFAULT TRUE,
			display_order INT DEFAULT 0,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		// Products table
		`CREATE TABLE IF NOT EXISTS products (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			category_id UUID REFERENCES categories(id),
			name VARCHAR(255) NOT NULL,
			slug VARCHAR(255) UNIQUE NOT NULL,
			description TEXT,
			short_description TEXT,
			sku VARCHAR(100) UNIQUE NOT NULL,
			price DECIMAL(10,2) NOT NULL,
			compare_at_price DECIMAL(10,2),
			cost_per_item DECIMAL(10,2),
			stock_quantity INT DEFAULT 0,
			low_stock_threshold INT DEFAULT 10,
			weight DECIMAL(8,3),
			is_physical BOOLEAN DEFAULT TRUE,
			status VARCHAR(20) DEFAULT 'draft',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(ctx, migration); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}

// CleanupTable truncates a table for test isolation
func CleanupTable(tableName string) error {
	ctx := context.Background()
	_, err := TestDB.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", tableName))
	return err
}

// SeedTestUser creates a test user
func SeedTestUser() (string, error) {
	ctx := context.Background()
	query := `
		INSERT INTO users (email, password_hash, first_name, last_name)
		VALUES ('test@example.com', '$2a$10$xxx', 'Test', 'User')
		RETURNING id
	`
	var id string
	err := TestDB.QueryRow(ctx, query).Scan(&id)
	return id, err
}

