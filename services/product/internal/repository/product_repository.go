// Package repository provides data access for the Product Service
//
// Chapter 22: Product Service
// ============================
// Product repository implementation

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

// Product represents a product entity
type Product struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Slug             string          `json:"slug"`
	Description      string          `json:"description"`
	ShortDescription string          `json:"short_description"`
	SKU              string          `json:"sku"`
	Price            decimal.Decimal `json:"price"`
	CompareAtPrice   decimal.Decimal `json:"compare_at_price"`
	StockQuantity    int             `json:"stock_quantity"`
	CategoryID       *string         `json:"category_id"`
	Status           string          `json:"status"`
	IsFeatured       bool            `json:"is_featured"`
	Tags             []string        `json:"tags"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// ProductFilter represents filters for listing products
type ProductFilter struct {
	CategoryID string
	Status     string
	Search     string
	MinPrice   *decimal.Decimal
	MaxPrice   *decimal.Decimal
	InStock    bool
	IsFeatured *bool
	Tags       []string
	Page       int
	PageSize   int
}

// ProductRepository defines the product data access interface
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id string) (*Product, error)
	GetBySKU(ctx context.Context, sku string) (*Product, error)
	GetBySlug(ctx context.Context, slug string) (*Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter *ProductFilter) ([]*Product, int, error)
	UpdateStock(ctx context.Context, id string, quantity int, operation string) error
	ReserveStock(ctx context.Context, orderID string, items []StockItem) (string, error)
	ReleaseStock(ctx context.Context, reservationID string) error
}

// StockItem represents a stock reservation item
type StockItem struct {
	ProductID string
	Quantity  int
}

// PostgresProductRepository implements ProductRepository
type PostgresProductRepository struct {
	db *sql.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *sql.DB) *PostgresProductRepository {
	return &PostgresProductRepository{db: db}
}

// Create creates a new product
func (r *PostgresProductRepository) Create(ctx context.Context, product *Product) error {
	if product.ID == "" {
		product.ID = uuid.New().String()
	}
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	query := `
		INSERT INTO products (
			id, name, slug, description, short_description, sku,
			price, compare_at_price, stock_quantity, category_id,
			status, is_featured, tags, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	_, err := r.db.ExecContext(ctx, query,
		product.ID,
		product.Name,
		product.Slug,
		product.Description,
		product.ShortDescription,
		product.SKU,
		product.Price,
		product.CompareAtPrice,
		product.StockQuantity,
		product.CategoryID,
		product.Status,
		product.IsFeatured,
		pq.Array(product.Tags),
		product.CreatedAt,
		product.UpdatedAt,
	)

	return err
}

// GetByID retrieves a product by ID
func (r *PostgresProductRepository) GetByID(ctx context.Context, id string) (*Product, error) {
	query := `
		SELECT id, name, slug, description, short_description, sku,
			   price, compare_at_price, stock_quantity, category_id,
			   status, is_featured, tags, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	product := &Product{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Slug,
		&product.Description,
		&product.ShortDescription,
		&product.SKU,
		&product.Price,
		&product.CompareAtPrice,
		&product.StockQuantity,
		&product.CategoryID,
		&product.Status,
		&product.IsFeatured,
		pq.Array(&product.Tags),
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return product, err
}

// GetBySKU retrieves a product by SKU
func (r *PostgresProductRepository) GetBySKU(ctx context.Context, sku string) (*Product, error) {
	query := `
		SELECT id, name, slug, description, short_description, sku,
			   price, compare_at_price, stock_quantity, category_id,
			   status, is_featured, tags, created_at, updated_at
		FROM products
		WHERE sku = $1
	`

	product := &Product{}
	err := r.db.QueryRowContext(ctx, query, sku).Scan(
		&product.ID,
		&product.Name,
		&product.Slug,
		&product.Description,
		&product.ShortDescription,
		&product.SKU,
		&product.Price,
		&product.CompareAtPrice,
		&product.StockQuantity,
		&product.CategoryID,
		&product.Status,
		&product.IsFeatured,
		pq.Array(&product.Tags),
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return product, err
}

// GetBySlug retrieves a product by slug
func (r *PostgresProductRepository) GetBySlug(ctx context.Context, slug string) (*Product, error) {
	query := `
		SELECT id, name, slug, description, short_description, sku,
			   price, compare_at_price, stock_quantity, category_id,
			   status, is_featured, tags, created_at, updated_at
		FROM products
		WHERE slug = $1
	`

	product := &Product{}
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&product.ID,
		&product.Name,
		&product.Slug,
		&product.Description,
		&product.ShortDescription,
		&product.SKU,
		&product.Price,
		&product.CompareAtPrice,
		&product.StockQuantity,
		&product.CategoryID,
		&product.Status,
		&product.IsFeatured,
		pq.Array(&product.Tags),
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return product, err
}

// Update updates a product
func (r *PostgresProductRepository) Update(ctx context.Context, product *Product) error {
	product.UpdatedAt = time.Now()

	query := `
		UPDATE products SET
			name = $2, slug = $3, description = $4, short_description = $5,
			sku = $6, price = $7, compare_at_price = $8, stock_quantity = $9,
			category_id = $10, status = $11, is_featured = $12, tags = $13,
			updated_at = $14
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query,
		product.ID,
		product.Name,
		product.Slug,
		product.Description,
		product.ShortDescription,
		product.SKU,
		product.Price,
		product.CompareAtPrice,
		product.StockQuantity,
		product.CategoryID,
		product.Status,
		product.IsFeatured,
		pq.Array(product.Tags),
		product.UpdatedAt,
	)

	return err
}

// Delete deletes a product
func (r *PostgresProductRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM products WHERE id = $1", id)
	return err
}

// List lists products with filters
func (r *PostgresProductRepository) List(ctx context.Context, filter *ProductFilter) ([]*Product, int, error) {
	// Build query
	conditions := []string{"1 = 1"}
	args := []interface{}{}
	argNum := 1

	if filter.CategoryID != "" {
		conditions = append(conditions, fmt.Sprintf("category_id = $%d", argNum))
		args = append(args, filter.CategoryID)
		argNum++
	}

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argNum))
		args = append(args, filter.Status)
		argNum++
	}

	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", argNum, argNum))
		args = append(args, "%"+filter.Search+"%")
		argNum++
	}

	if filter.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price >= $%d", argNum))
		args = append(args, filter.MinPrice)
		argNum++
	}

	if filter.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price <= $%d", argNum))
		args = append(args, filter.MaxPrice)
		argNum++
	}

	if filter.InStock {
		conditions = append(conditions, "stock_quantity > 0")
	}

	if filter.IsFeatured != nil {
		conditions = append(conditions, fmt.Sprintf("is_featured = $%d", argNum))
		args = append(args, *filter.IsFeatured)
		argNum++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products WHERE %s", whereClause)
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}

	offset := (filter.Page - 1) * filter.PageSize
	args = append(args, filter.PageSize, offset)

	query := fmt.Sprintf(`
		SELECT id, name, slug, description, short_description, sku,
			   price, compare_at_price, stock_quantity, category_id,
			   status, is_featured, tags, created_at, updated_at
		FROM products
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argNum, argNum+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []*Product
	for rows.Next() {
		product := &Product{}
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Slug,
			&product.Description,
			&product.ShortDescription,
			&product.SKU,
			&product.Price,
			&product.CompareAtPrice,
			&product.StockQuantity,
			&product.CategoryID,
			&product.Status,
			&product.IsFeatured,
			pq.Array(&product.Tags),
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		products = append(products, product)
	}

	return products, total, nil
}

// UpdateStock updates product stock
func (r *PostgresProductRepository) UpdateStock(ctx context.Context, id string, quantity int, operation string) error {
	var query string
	switch operation {
	case "add":
		query = "UPDATE products SET stock_quantity = stock_quantity + $2, updated_at = $3 WHERE id = $1"
	case "remove":
		query = "UPDATE products SET stock_quantity = stock_quantity - $2, updated_at = $3 WHERE id = $1 AND stock_quantity >= $2"
	case "set":
		query = "UPDATE products SET stock_quantity = $2, updated_at = $3 WHERE id = $1"
	default:
		return fmt.Errorf("invalid operation: %s", operation)
	}

	result, err := r.db.ExecContext(ctx, query, id, quantity, time.Now())
	if err != nil {
		return err
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("insufficient stock or product not found")
	}

	return nil
}

// ReserveStock reserves stock for an order
func (r *PostgresProductRepository) ReserveStock(ctx context.Context, orderID string, items []StockItem) (string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	reservationID := uuid.New().String()

	// Create reservation
	_, err = tx.ExecContext(ctx,
		"INSERT INTO stock_reservations (id, order_id, status, created_at) VALUES ($1, $2, 'pending', $3)",
		reservationID, orderID, time.Now(),
	)
	if err != nil {
		return "", err
	}

	// Reserve each item
	for _, item := range items {
		// Check and decrement stock
		result, err := tx.ExecContext(ctx,
			"UPDATE products SET stock_quantity = stock_quantity - $2, updated_at = $3 WHERE id = $1 AND stock_quantity >= $2",
			item.ProductID, item.Quantity, time.Now(),
		)
		if err != nil {
			return "", err
		}

		affected, _ := result.RowsAffected()
		if affected == 0 {
			return "", fmt.Errorf("insufficient stock for product %s", item.ProductID)
		}

		// Record reservation item
		_, err = tx.ExecContext(ctx,
			"INSERT INTO stock_reservation_items (reservation_id, product_id, quantity) VALUES ($1, $2, $3)",
			reservationID, item.ProductID, item.Quantity,
		)
		if err != nil {
			return "", err
		}
	}

	// Update reservation status
	_, err = tx.ExecContext(ctx,
		"UPDATE stock_reservations SET status = 'confirmed' WHERE id = $1",
		reservationID,
	)
	if err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return reservationID, nil
}

// ReleaseStock releases reserved stock
func (r *PostgresProductRepository) ReleaseStock(ctx context.Context, reservationID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Get reservation items
	rows, err := tx.QueryContext(ctx,
		"SELECT product_id, quantity FROM stock_reservation_items WHERE reservation_id = $1",
		reservationID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	// Release each item
	for rows.Next() {
		var productID string
		var quantity int
		if err := rows.Scan(&productID, &quantity); err != nil {
			return err
		}

		_, err := tx.ExecContext(ctx,
			"UPDATE products SET stock_quantity = stock_quantity + $2, updated_at = $3 WHERE id = $1",
			productID, quantity, time.Now(),
		)
		if err != nil {
			return err
		}
	}

	// Update reservation status
	_, err = tx.ExecContext(ctx,
		"UPDATE stock_reservations SET status = 'released', updated_at = $2 WHERE id = $1",
		reservationID, time.Now(),
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

