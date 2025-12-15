# Chapter 2: Database Design & PostgreSQL

> **Branch:** `chapter-02-database-design`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Design a scalable e-commerce database schema
- Understand PostgreSQL data types and when to use them
- Set up PostgreSQL using Docker
- Implement database migrations with golang-migrate
- Connect to PostgreSQL using pgx (the fastest Go Postgres driver)
- Understand connection pooling and why it matters

---

## 📚 Prerequisites

- Completed Chapter 1
- Docker running
- Basic SQL knowledge

---

## 🗃️ E-Commerce Database Schema

### Entity Relationship Diagram

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│    users     │     │   products   │     │  categories  │
├──────────────┤     ├──────────────┤     ├──────────────┤
│ id (PK)      │     │ id (PK)      │     │ id (PK)      │
│ email        │     │ name         │     │ name         │
│ password     │     │ slug         │     │ slug         │
│ first_name   │     │ description  │     │ parent_id    │
│ last_name    │     │ price        │     │ created_at   │
│ phone        │     │ category_id  │     │ updated_at   │
│ role         │     │ stock        │     └──────────────┘
│ created_at   │     │ is_active    │            │
│ updated_at   │     │ created_at   │            │
└──────────────┘     │ updated_at   │◄───────────┘
       │             └──────────────┘
       │                    │
       │                    │
       ▼                    ▼
┌──────────────┐     ┌──────────────┐
│   orders     │     │  cart_items  │
├──────────────┤     ├──────────────┤
│ id (PK)      │     │ id (PK)      │
│ user_id (FK) │     │ user_id (FK) │
│ status       │     │ product_id   │
│ total        │     │ quantity     │
│ created_at   │     │ created_at   │
│ updated_at   │     │ updated_at   │
└──────────────┘     └──────────────┘
       │
       ▼
┌──────────────┐
│ order_items  │
├──────────────┤
│ id (PK)      │
│ order_id(FK) │
│ product_id   │
│ quantity     │
│ price        │
│ created_at   │
└──────────────┘
```

---

## 📖 Step-by-Step Tutorial

### Step 1: Start PostgreSQL with Docker

First, make sure our Docker services are running:

```bash
# Start only PostgreSQL
docker-compose up -d postgres

# Verify it's running
docker-compose ps
```

### Step 2: Install golang-migrate

golang-migrate is a database migration tool:

```bash
# macOS
brew install golang-migrate

# Linux
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/

# Verify installation
migrate --version
```

### Step 3: Create First Migration

```bash
# Create migrations directory
mkdir -p migrations

# Create the first migration
migrate create -ext sql -dir migrations -seq create_users_table
```

This creates two files:
- `migrations/000001_create_users_table.up.sql` - Apply changes
- `migrations/000001_create_users_table.down.sql` - Rollback changes

### Step 4: Write the Users Migration

`migrations/000001_create_users_table.up.sql`:

```sql
-- Users table for customer and admin accounts
-- We use UUID for primary keys for better distribution and security

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create enum for user roles
CREATE TYPE user_role AS ENUM ('customer', 'admin', 'super_admin');

-- Create users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    role user_role NOT NULL DEFAULT 'customer',
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for common queries
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_created_at ON users(created_at);

-- Create trigger to update updated_at automatically
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

`migrations/000001_create_users_table.down.sql`:

```sql
-- Rollback users table
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS user_role;
```

### Step 5: Create Database Connection Module

Create `internal/database/postgres.go`:

```go
package database

import (
    "context"
    "fmt"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/rs/zerolog/log"

    "github.com/yourusername/go-ecommerce/internal/config"
)

// DB holds the database connection pool
var DB *pgxpool.Pool

// Connect establishes a connection pool to PostgreSQL
func Connect(cfg *config.DatabaseConfig) (*pgxpool.Pool, error) {
    // Build connection string
    dsn := fmt.Sprintf(
        "postgres://%s:%s@%s:%d/%s?sslmode=%s",
        cfg.User,
        cfg.Password,
        cfg.Host,
        cfg.Port,
        cfg.DBName,
        cfg.SSLMode,
    )

    // Configure the connection pool
    poolConfig, err := pgxpool.ParseConfig(dsn)
    if err != nil {
        return nil, fmt.Errorf("unable to parse config: %w", err)
    }

    // Set pool configuration
    poolConfig.MaxConns = int32(cfg.MaxOpenConns)
    poolConfig.MinConns = int32(cfg.MaxIdleConns)
    poolConfig.MaxConnLifetime = cfg.ConnMaxLifetime
    poolConfig.MaxConnIdleTime = 5 * time.Minute

    // Create the connection pool
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
    if err != nil {
        return nil, fmt.Errorf("unable to create connection pool: %w", err)
    }

    // Verify connection
    if err := pool.Ping(ctx); err != nil {
        return nil, fmt.Errorf("unable to ping database: %w", err)
    }

    log.Info().
        Str("host", cfg.Host).
        Int("port", cfg.Port).
        Str("database", cfg.DBName).
        Msg("Connected to PostgreSQL")

    DB = pool
    return pool, nil
}

// Close closes the database connection pool
func Close() {
    if DB != nil {
        DB.Close()
        log.Info().Msg("Database connection closed")
    }
}
```

### Step 6: Run Migrations

```bash
# Run all migrations
make migrate-up

# Or manually
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ecommerce?sslmode=disable" up
```

---

## 🎯 Database Design Principles

### 1. Use UUIDs for Primary Keys

```sql
id UUID PRIMARY KEY DEFAULT uuid_generate_v4()
```

**Benefits:**
- No sequential enumeration (security)
- Works across distributed systems
- Can be generated client-side
- No database round-trip for ID generation

### 2. Use ENUMs for Fixed Values

```sql
CREATE TYPE user_role AS ENUM ('customer', 'admin', 'super_admin');
```

**Benefits:**
- Type safety at database level
- Self-documenting schema
- Prevents invalid values
- Efficient storage

### 3. Always Add Timestamps

```sql
created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
```

**Benefits:**
- Audit trail
- Debugging
- Sorting
- Cache invalidation

### 4. Use Proper Indexes

```sql
-- For exact matches
CREATE INDEX idx_users_email ON users(email);

-- For range queries
CREATE INDEX idx_users_created_at ON users(created_at);

-- For partial matches (later chapters)
CREATE INDEX idx_products_name_gin ON products USING gin(name gin_trgm_ops);
```

---

## 🔧 Connection Pooling Explained

### Why Connection Pooling?

Without pooling:
```
Request 1 → Open Connection → Query → Close Connection
Request 2 → Open Connection → Query → Close Connection
Request 3 → Open Connection → Query → Close Connection
```

With pooling:
```
                    ┌─ Connection 1 ─┐
Request 1,4,7 →    │                 │
Request 2,5,8 →    │   Pool (pgx)    │  ← Database
Request 3,6,9 →    │                 │
                    └─ Connection N ─┘
```

### Pool Configuration

```go
poolConfig.MaxConns = 25        // Maximum connections
poolConfig.MinConns = 5         // Minimum idle connections
poolConfig.MaxConnLifetime = 1h // Reconnect after this time
poolConfig.MaxConnIdleTime = 5m // Close idle connections
```

### Guidelines

| Metric | Rule of Thumb |
|--------|---------------|
| MaxConns | (CPU cores × 2) + effective_spindle_count |
| MinConns | 10-20% of MaxConns |
| MaxConnLifetime | 1 hour (to handle DB failovers) |

---

## ✅ Verification

### Check Tables Created

```bash
# Connect to database
docker exec -it ecommerce-postgres psql -U postgres -d ecommerce

# List tables
\dt

# Describe users table
\d users

# Exit
\q
```

### Test Connection in Go

```go
func TestDatabaseConnection(t *testing.T) {
    cfg, _ := config.Load()
    pool, err := database.Connect(&cfg.Database)
    
    assert.NoError(t, err)
    assert.NotNil(t, pool)
    
    // Test query
    var result int
    err = pool.QueryRow(context.Background(), "SELECT 1").Scan(&result)
    assert.NoError(t, err)
    assert.Equal(t, 1, result)
}
```

---

## 📝 Complete Migration Files

We'll create all the initial migrations for our e-commerce schema. Check the `migrations/` directory for:

1. `000001_create_users_table` - Users
2. `000002_create_categories_table` - Categories
3. `000003_create_products_table` - Products
4. `000004_create_addresses_table` - User addresses
5. `000005_create_carts_table` - Shopping carts
6. `000006_create_orders_table` - Orders

---

## 📝 Exercises

1. **Add a migration** for a `user_sessions` table to track login sessions

2. **Create an index** on the `products` table for price range queries

3. **Add a composite index** for finding active products by category

4. **Implement soft delete** by adding a `deleted_at` column

---

## 🔜 Next Chapter

In **Chapter 3: Building Your First REST API**, we'll:
- Create CRUD endpoints for users
- Implement request/response handling
- Add pagination and filtering
- Handle errors properly

---

## 📚 Additional Resources

- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [pgx Documentation](https://github.com/jackc/pgx)
- [golang-migrate](https://github.com/golang-migrate/migrate)
- [Use The Index, Luke](https://use-the-index-luke.com/)

