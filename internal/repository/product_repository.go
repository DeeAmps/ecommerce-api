// Package repository - Product Repository
//
// Chapter 6: Product Catalog
// ==========================
// Data access layer for products

package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/yourusername/go-ecommerce/internal/models"
)

// ProductRepository handles product data access
type ProductRepository struct {
	db *pgxpool.Pool
}

// NewProductRepository creates a new ProductRepository
func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create inserts a new product
func (r *ProductRepository) Create(ctx context.Context, product *models.Product) error {
	query := `
		INSERT INTO products (
			name, slug, description, short_description, sku, price,
			compare_at_price, cost_price, stock_quantity, low_stock_threshold,
			track_inventory, allow_backorder, category_id, weight, length,
			width, height, meta_title, meta_description, status, is_featured
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21
		) RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		product.Name,
		product.Slug,
		product.Description,
		product.ShortDescription,
		product.SKU,
		product.Price,
		product.CompareAtPrice,
		product.CostPrice,
		product.StockQuantity,
		product.LowStockThreshold,
		product.TrackInventory,
		product.AllowBackorder,
		product.CategoryID,
		product.Weight,
		product.Length,
		product.Width,
		product.Height,
		product.MetaTitle,
		product.MetaDescription,
		product.Status,
		product.IsFeatured,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)

	if err != nil {
		if isDuplicateKeyError(err) {
			return fmt.Errorf("%w: product with this slug or SKU already exists", ErrDuplicateKey)
		}
		return fmt.Errorf("failed to create product: %w", err)
	}

	return nil
}

// GetByID retrieves a product by ID
func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	query := `
		SELECT id, name, slug, description, short_description, sku, price,
			   compare_at_price, cost_price, stock_quantity, low_stock_threshold,
			   track_inventory, allow_backorder, category_id, weight, length,
			   width, height, meta_title, meta_description, status, is_featured,
			   published_at, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	product := &models.Product{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Slug,
		&product.Description,
		&product.ShortDescription,
		&product.SKU,
		&product.Price,
		&product.CompareAtPrice,
		&product.CostPrice,
		&product.StockQuantity,
		&product.LowStockThreshold,
		&product.TrackInventory,
		&product.AllowBackorder,
		&product.CategoryID,
		&product.Weight,
		&product.Length,
		&product.Width,
		&product.Height,
		&product.MetaTitle,
		&product.MetaDescription,
		&product.Status,
		&product.IsFeatured,
		&product.PublishedAt,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

// GetBySlug retrieves a product by slug
func (r *ProductRepository) GetBySlug(ctx context.Context, slug string) (*models.Product, error) {
	query := `
		SELECT id, name, slug, description, short_description, sku, price,
			   compare_at_price, cost_price, stock_quantity, low_stock_threshold,
			   track_inventory, allow_backorder, category_id, weight, length,
			   width, height, meta_title, meta_description, status, is_featured,
			   published_at, created_at, updated_at
		FROM products
		WHERE slug = $1
	`

	product := &models.Product{}
	err := r.db.QueryRow(ctx, query, slug).Scan(
		&product.ID,
		&product.Name,
		&product.Slug,
		&product.Description,
		&product.ShortDescription,
		&product.SKU,
		&product.Price,
		&product.CompareAtPrice,
		&product.CostPrice,
		&product.StockQuantity,
		&product.LowStockThreshold,
		&product.TrackInventory,
		&product.AllowBackorder,
		&product.CategoryID,
		&product.Weight,
		&product.Length,
		&product.Width,
		&product.Height,
		&product.MetaTitle,
		&product.MetaDescription,
		&product.Status,
		&product.IsFeatured,
		&product.PublishedAt,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get product by slug: %w", err)
	}

	return product, nil
}

// Update updates a product
func (r *ProductRepository) Update(ctx context.Context, product *models.Product) error {
	query := `
		UPDATE products SET
			name = $1, slug = $2, description = $3, short_description = $4,
			sku = $5, price = $6, compare_at_price = $7, cost_price = $8,
			stock_quantity = $9, low_stock_threshold = $10, track_inventory = $11,
			allow_backorder = $12, category_id = $13, weight = $14, length = $15,
			width = $16, height = $17, meta_title = $18, meta_description = $19,
			status = $20, is_featured = $21, published_at = $22, updated_at = NOW()
		WHERE id = $23
		RETURNING updated_at
	`

	err := r.db.QueryRow(ctx, query,
		product.Name,
		product.Slug,
		product.Description,
		product.ShortDescription,
		product.SKU,
		product.Price,
		product.CompareAtPrice,
		product.CostPrice,
		product.StockQuantity,
		product.LowStockThreshold,
		product.TrackInventory,
		product.AllowBackorder,
		product.CategoryID,
		product.Weight,
		product.Length,
		product.Width,
		product.Height,
		product.MetaTitle,
		product.MetaDescription,
		product.Status,
		product.IsFeatured,
		product.PublishedAt,
		product.ID,
	).Scan(&product.UpdatedAt)

	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrNotFound
		}
		return fmt.Errorf("failed to update product: %w", err)
	}

	return nil
}

// Delete removes a product
func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM products WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// List retrieves products with filtering and pagination
func (r *ProductRepository) List(ctx context.Context, filter *models.ProductFilter, pagination *models.Pagination) ([]*models.Product, error) {
	// Build dynamic query
	baseQuery := `
		SELECT id, name, slug, description, short_description, sku, price,
			   compare_at_price, cost_price, stock_quantity, low_stock_threshold,
			   track_inventory, allow_backorder, category_id, weight, length,
			   width, height, meta_title, meta_description, status, is_featured,
			   published_at, created_at, updated_at
		FROM products
	`

	countQuery := `SELECT COUNT(*) FROM products`

	whereClause, args := r.buildWhereClause(filter)

	// Get total count
	err := r.db.QueryRow(ctx, countQuery+whereClause, args...).Scan(&pagination.Total)
	if err != nil {
		return nil, fmt.Errorf("failed to count products: %w", err)
	}

	// Add pagination
	args = append(args, pagination.PageSize, pagination.Offset())
	fullQuery := baseQuery + whereClause + fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.db.Query(ctx, fullQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		product := &models.Product{}
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Slug,
			&product.Description,
			&product.ShortDescription,
			&product.SKU,
			&product.Price,
			&product.CompareAtPrice,
			&product.CostPrice,
			&product.StockQuantity,
			&product.LowStockThreshold,
			&product.TrackInventory,
			&product.AllowBackorder,
			&product.CategoryID,
			&product.Weight,
			&product.Length,
			&product.Width,
			&product.Height,
			&product.MetaTitle,
			&product.MetaDescription,
			&product.Status,
			&product.IsFeatured,
			&product.PublishedAt,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, product)
	}

	return products, nil
}

// buildWhereClause builds a dynamic WHERE clause from filters
func (r *ProductRepository) buildWhereClause(filter *models.ProductFilter) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argNum := 1

	if filter == nil {
		return "", args
	}

	if filter.CategoryID != nil {
		conditions = append(conditions, fmt.Sprintf("category_id = $%d", argNum))
		args = append(args, *filter.CategoryID)
		argNum++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argNum))
		args = append(args, *filter.Status)
		argNum++
	}

	if filter.IsFeatured != nil {
		conditions = append(conditions, fmt.Sprintf("is_featured = $%d", argNum))
		args = append(args, *filter.IsFeatured)
		argNum++
	}

	if filter.InStock != nil && *filter.InStock {
		conditions = append(conditions, "(stock_quantity > 0 OR allow_backorder = true)")
	}

	if filter.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price >= $%d", argNum))
		args = append(args, *filter.MinPrice)
		argNum++
	}

	if filter.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price <= $%d", argNum))
		args = append(args, *filter.MaxPrice)
		argNum++
	}

	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", argNum, argNum))
		args = append(args, "%"+filter.Search+"%")
		argNum++
	}

	if len(conditions) == 0 {
		return "", args
	}

	return " WHERE " + strings.Join(conditions, " AND "), args
}

// UpdateStock updates the stock quantity for a product
func (r *ProductRepository) UpdateStock(ctx context.Context, id uuid.UUID, quantity int) error {
	query := `
		UPDATE products
		SET stock_quantity = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, quantity, id)
	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// DecrementStock decrements the stock by a given amount
func (r *ProductRepository) DecrementStock(ctx context.Context, id uuid.UUID, amount int) error {
	query := `
		UPDATE products
		SET stock_quantity = stock_quantity - $1, updated_at = NOW()
		WHERE id = $2 AND stock_quantity >= $1
	`

	result, err := r.db.Exec(ctx, query, amount, id)
	if err != nil {
		return fmt.Errorf("failed to decrement stock: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("insufficient stock")
	}

	return nil
}

// GetFeaturedProducts retrieves featured products
func (r *ProductRepository) GetFeaturedProducts(ctx context.Context, limit int) ([]*models.Product, error) {
	query := `
		SELECT id, name, slug, description, short_description, sku, price,
			   compare_at_price, cost_price, stock_quantity, low_stock_threshold,
			   track_inventory, allow_backorder, category_id, weight, length,
			   width, height, meta_title, meta_description, status, is_featured,
			   published_at, created_at, updated_at
		FROM products
		WHERE is_featured = true AND status = 'active'
		ORDER BY created_at DESC
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get featured products: %w", err)
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		product := &models.Product{}
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Slug,
			&product.Description,
			&product.ShortDescription,
			&product.SKU,
			&product.Price,
			&product.CompareAtPrice,
			&product.CostPrice,
			&product.StockQuantity,
			&product.LowStockThreshold,
			&product.TrackInventory,
			&product.AllowBackorder,
			&product.CategoryID,
			&product.Weight,
			&product.Length,
			&product.Width,
			&product.Height,
			&product.MetaTitle,
			&product.MetaDescription,
			&product.Status,
			&product.IsFeatured,
			&product.PublishedAt,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, product)
	}

	return products, nil
}

// GetProductsByCategory retrieves products by category
func (r *ProductRepository) GetProductsByCategory(ctx context.Context, categoryID uuid.UUID, pagination *models.Pagination) ([]*models.Product, error) {
	filter := &models.ProductFilter{
		CategoryID: &categoryID,
		Status:     func() *models.ProductStatus { s := models.ProductStatusActive; return &s }(),
	}
	return r.List(ctx, filter, pagination)
}

// SearchProducts performs a text search on products
func (r *ProductRepository) SearchProducts(ctx context.Context, searchTerm string, pagination *models.Pagination) ([]*models.Product, error) {
	filter := &models.ProductFilter{
		Search: searchTerm,
		Status: func() *models.ProductStatus { s := models.ProductStatusActive; return &s }(),
	}
	return r.List(ctx, filter, pagination)
}

// GetLowStockProducts retrieves products that are below their low stock threshold
func (r *ProductRepository) GetLowStockProducts(ctx context.Context) ([]*models.Product, error) {
	query := `
		SELECT id, name, slug, sku, stock_quantity, low_stock_threshold
		FROM products
		WHERE track_inventory = true
		  AND low_stock_threshold IS NOT NULL
		  AND stock_quantity <= low_stock_threshold
		ORDER BY stock_quantity ASC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get low stock products: %w", err)
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		product := &models.Product{}
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Slug,
			&product.SKU,
			&product.StockQuantity,
			&product.LowStockThreshold,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, product)
	}

	return products, nil
}

// AddProductImage adds an image to a product
func (r *ProductRepository) AddProductImage(ctx context.Context, image *models.ProductImage) error {
	query := `
		INSERT INTO product_images (product_id, url, alt_text, sort_order, is_primary)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(ctx, query,
		image.ProductID,
		image.URL,
		image.AltText,
		image.SortOrder,
		image.IsPrimary,
	).Scan(&image.ID, &image.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to add product image: %w", err)
	}

	return nil
}

// GetProductImages retrieves all images for a product
func (r *ProductRepository) GetProductImages(ctx context.Context, productID uuid.UUID) ([]models.ProductImage, error) {
	query := `
		SELECT id, product_id, url, alt_text, sort_order, is_primary, created_at
		FROM product_images
		WHERE product_id = $1
		ORDER BY sort_order ASC
	`

	rows, err := r.db.Query(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product images: %w", err)
	}
	defer rows.Close()

	var images []models.ProductImage
	for rows.Next() {
		var img models.ProductImage
		err := rows.Scan(
			&img.ID,
			&img.ProductID,
			&img.URL,
			&img.AltText,
			&img.SortOrder,
			&img.IsPrimary,
			&img.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan image: %w", err)
		}
		images = append(images, img)
	}

	return images, nil
}

// DeleteProductImage removes an image from a product
func (r *ProductRepository) DeleteProductImage(ctx context.Context, imageID uuid.UUID) error {
	query := `DELETE FROM product_images WHERE id = $1`

	result, err := r.db.Exec(ctx, query, imageID)
	if err != nil {
		return fmt.Errorf("failed to delete product image: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// CheckStock verifies if requested quantity is available
func (r *ProductRepository) CheckStock(ctx context.Context, productID uuid.UUID, quantity int) (bool, error) {
	query := `
		SELECT stock_quantity, track_inventory, allow_backorder
		FROM products
		WHERE id = $1
	`

	var stockQty int
	var trackInventory, allowBackorder bool

	err := r.db.QueryRow(ctx, query, productID).Scan(&stockQty, &trackInventory, &allowBackorder)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, ErrNotFound
		}
		return false, fmt.Errorf("failed to check stock: %w", err)
	}

	// If not tracking inventory or allowing backorders, stock is always available
	if !trackInventory || allowBackorder {
		return true, nil
	}

	return stockQty >= quantity, nil
}

// GetProductPrices retrieves prices for multiple products (for cart calculations)
func (r *ProductRepository) GetProductPrices(ctx context.Context, productIDs []uuid.UUID) (map[uuid.UUID]decimal.Decimal, error) {
	query := `
		SELECT id, price
		FROM products
		WHERE id = ANY($1)
	`

	rows, err := r.db.Query(ctx, query, productIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get product prices: %w", err)
	}
	defer rows.Close()

	prices := make(map[uuid.UUID]decimal.Decimal)
	for rows.Next() {
		var id uuid.UUID
		var price decimal.Decimal
		if err := rows.Scan(&id, &price); err != nil {
			return nil, fmt.Errorf("failed to scan price: %w", err)
		}
		prices[id] = price
	}

	return prices, nil
}

