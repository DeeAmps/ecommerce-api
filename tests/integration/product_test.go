// Package integration - Product Integration Tests
//
// Chapter 10: Testing Strategies
// ==============================
// Integration tests for product operations

package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProductRepository_Create(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("products")

	ctx := context.Background()

	query := `
		INSERT INTO products (name, slug, sku, price, stock_quantity, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	var productID uuid.UUID
	err := TestDB.QueryRow(ctx, query,
		"Test Product",
		"test-product",
		"TEST-001",
		decimal.NewFromFloat(99.99),
		100,
		"active",
	).Scan(&productID)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, productID)
}

func TestProductRepository_GetBySlug(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("products")

	ctx := context.Background()

	// Seed product
	slug := "findable-product"
	seedQuery := `
		INSERT INTO products (name, slug, sku, price, stock_quantity, status)
		VALUES ('Findable Product', $1, 'FIND-001', 49.99, 50, 'active')
	`
	_, err := TestDB.Exec(ctx, seedQuery, slug)
	require.NoError(t, err)

	// Find product
	findQuery := `SELECT id, name, slug, price FROM products WHERE slug = $1`

	var id uuid.UUID
	var name, foundSlug string
	var price decimal.Decimal

	err = TestDB.QueryRow(ctx, findQuery, slug).Scan(&id, &name, &foundSlug, &price)
	require.NoError(t, err)

	assert.Equal(t, slug, foundSlug)
	assert.Equal(t, "Findable Product", name)
}

func TestProductRepository_UniqueSKU(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("products")

	ctx := context.Background()

	sku := "UNIQUE-SKU"
	query := `
		INSERT INTO products (name, slug, sku, price, stock_quantity, status)
		VALUES ($1, $2, $3, 19.99, 10, 'active')
	`

	// First product
	_, err := TestDB.Exec(ctx, query, "Product 1", "product-1", sku)
	require.NoError(t, err)

	// Second product with same SKU should fail
	_, err = TestDB.Exec(ctx, query, "Product 2", "product-2", sku)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate key")
}

func TestProductRepository_StockManagement(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("products")

	ctx := context.Background()

	// Create product with stock
	createQuery := `
		INSERT INTO products (name, slug, sku, price, stock_quantity, status)
		VALUES ('Stock Test', 'stock-test', 'STOCK-001', 29.99, 100, 'active')
		RETURNING id
	`
	var productID uuid.UUID
	err := TestDB.QueryRow(ctx, createQuery).Scan(&productID)
	require.NoError(t, err)

	// Decrement stock
	decrementQuery := `
		UPDATE products 
		SET stock_quantity = stock_quantity - $1 
		WHERE id = $2 AND stock_quantity >= $1
		RETURNING stock_quantity
	`
	var newStock int
	err = TestDB.QueryRow(ctx, decrementQuery, 10, productID).Scan(&newStock)
	require.NoError(t, err)
	assert.Equal(t, 90, newStock)

	// Try to decrement more than available
	err = TestDB.QueryRow(ctx, decrementQuery, 100, productID).Scan(&newStock)
	assert.Error(t, err) // Should fail since 100 > 90
}

func TestProductRepository_Search(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("products")

	ctx := context.Background()

	// Seed multiple products
	products := []struct {
		name   string
		slug   string
		sku    string
		status string
	}{
		{"iPhone 15 Pro", "iphone-15-pro", "IP15P", "active"},
		{"iPhone 15", "iphone-15", "IP15", "active"},
		{"Samsung Galaxy", "samsung-galaxy", "SG24", "active"},
		{"Draft Product", "draft-product", "DRAFT", "draft"},
	}

	for _, p := range products {
		query := `
			INSERT INTO products (name, slug, sku, price, stock_quantity, status)
			VALUES ($1, $2, $3, 999.99, 10, $4)
		`
		_, err := TestDB.Exec(ctx, query, p.name, p.slug, p.sku, p.status)
		require.NoError(t, err)
	}

	// Search for iPhone products
	searchQuery := `
		SELECT COUNT(*) FROM products 
		WHERE name ILIKE $1 AND status = 'active'
	`
	var count int
	err := TestDB.QueryRow(ctx, searchQuery, "%iPhone%").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	// Count active products
	activeQuery := `SELECT COUNT(*) FROM products WHERE status = 'active'`
	err = TestDB.QueryRow(ctx, activeQuery).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

func TestProductRepository_PriceFilter(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("products")

	ctx := context.Background()

	// Seed products with different prices
	prices := []struct {
		name  string
		slug  string
		sku   string
		price float64
	}{
		{"Cheap Item", "cheap", "CHEAP", 9.99},
		{"Medium Item", "medium", "MED", 49.99},
		{"Expensive Item", "expensive", "EXP", 199.99},
	}

	for _, p := range prices {
		query := `
			INSERT INTO products (name, slug, sku, price, stock_quantity, status)
			VALUES ($1, $2, $3, $4, 10, 'active')
		`
		_, err := TestDB.Exec(ctx, query, p.name, p.slug, p.sku, p.price)
		require.NoError(t, err)
	}

	// Filter by price range
	filterQuery := `
		SELECT COUNT(*) FROM products 
		WHERE price >= $1 AND price <= $2
	`
	var count int
	err := TestDB.QueryRow(ctx, filterQuery, 10.00, 100.00).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count) // Only medium item (49.99)
}

