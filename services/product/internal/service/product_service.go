// Package service provides business logic for the Product Service
//
// Chapter 22: Product Service
// ============================
// Product service implementation

package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/yourusername/go-ecommerce/services/product/internal/repository"
)

// ProductService provides product business logic
type ProductService struct {
	repo   repository.ProductRepository
	logger *slog.Logger
}

// NewProductService creates a new product service
func NewProductService(repo repository.ProductRepository, logger *slog.Logger) *ProductService {
	return &ProductService{
		repo:   repo,
		logger: logger,
	}
}

// CreateProductInput represents input for creating a product
type CreateProductInput struct {
	Name             string
	Description      string
	ShortDescription string
	SKU              string
	Price            decimal.Decimal
	CompareAtPrice   decimal.Decimal
	StockQuantity    int
	CategoryID       string
	Status           string
	IsFeatured       bool
	Tags             []string
}

// UpdateProductInput represents input for updating a product
type UpdateProductInput struct {
	ID               string
	Name             *string
	Description      *string
	ShortDescription *string
	SKU              *string
	Price            *decimal.Decimal
	CompareAtPrice   *decimal.Decimal
	StockQuantity    *int
	CategoryID       *string
	Status           *string
	IsFeatured       *bool
	Tags             []string
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(ctx context.Context, input *CreateProductInput) (*repository.Product, error) {
	// Validate input
	if err := s.validateCreateInput(input); err != nil {
		return nil, err
	}

	// Generate slug
	slug := s.generateSlug(input.Name)

	// Check for duplicate slug
	existing, _ := s.repo.GetBySlug(ctx, slug)
	if existing != nil {
		slug = fmt.Sprintf("%s-%d", slug, len(slug))
	}

	// Check for duplicate SKU
	if input.SKU != "" {
		existing, _ := s.repo.GetBySKU(ctx, input.SKU)
		if existing != nil {
			return nil, fmt.Errorf("product with SKU %s already exists", input.SKU)
		}
	}

	product := &repository.Product{
		Name:             input.Name,
		Slug:             slug,
		Description:      input.Description,
		ShortDescription: input.ShortDescription,
		SKU:              input.SKU,
		Price:            input.Price,
		CompareAtPrice:   input.CompareAtPrice,
		StockQuantity:    input.StockQuantity,
		Status:           input.Status,
		IsFeatured:       input.IsFeatured,
		Tags:             input.Tags,
	}

	if input.CategoryID != "" {
		product.CategoryID = &input.CategoryID
	}

	if product.Status == "" {
		product.Status = "draft"
	}

	if err := s.repo.Create(ctx, product); err != nil {
		s.logger.Error("Failed to create product", "error", err)
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	s.logger.Info("Product created", "product_id", product.ID, "name", product.Name)

	return product, nil
}

// GetProduct retrieves a product by ID
func (s *ProductService) GetProduct(ctx context.Context, id string) (*repository.Product, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	if product == nil {
		return nil, fmt.Errorf("product not found")
	}

	return product, nil
}

// GetProductBySKU retrieves a product by SKU
func (s *ProductService) GetProductBySKU(ctx context.Context, sku string) (*repository.Product, error) {
	product, err := s.repo.GetBySKU(ctx, sku)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	if product == nil {
		return nil, fmt.Errorf("product not found")
	}

	return product, nil
}

// UpdateProduct updates a product
func (s *ProductService) UpdateProduct(ctx context.Context, input *UpdateProductInput) (*repository.Product, error) {
	product, err := s.repo.GetByID(ctx, input.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	if product == nil {
		return nil, fmt.Errorf("product not found")
	}

	// Apply updates
	if input.Name != nil {
		product.Name = *input.Name
		product.Slug = s.generateSlug(*input.Name)
	}
	if input.Description != nil {
		product.Description = *input.Description
	}
	if input.ShortDescription != nil {
		product.ShortDescription = *input.ShortDescription
	}
	if input.SKU != nil {
		// Check for duplicate SKU
		existing, _ := s.repo.GetBySKU(ctx, *input.SKU)
		if existing != nil && existing.ID != product.ID {
			return nil, fmt.Errorf("product with SKU %s already exists", *input.SKU)
		}
		product.SKU = *input.SKU
	}
	if input.Price != nil {
		product.Price = *input.Price
	}
	if input.CompareAtPrice != nil {
		product.CompareAtPrice = *input.CompareAtPrice
	}
	if input.StockQuantity != nil {
		product.StockQuantity = *input.StockQuantity
	}
	if input.CategoryID != nil {
		product.CategoryID = input.CategoryID
	}
	if input.Status != nil {
		product.Status = *input.Status
	}
	if input.IsFeatured != nil {
		product.IsFeatured = *input.IsFeatured
	}
	if len(input.Tags) > 0 {
		product.Tags = input.Tags
	}

	if err := s.repo.Update(ctx, product); err != nil {
		s.logger.Error("Failed to update product", "error", err, "product_id", input.ID)
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	s.logger.Info("Product updated", "product_id", product.ID)

	return product, nil
}

// DeleteProduct deletes a product
func (s *ProductService) DeleteProduct(ctx context.Context, id string) error {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get product: %w", err)
	}

	if product == nil {
		return fmt.Errorf("product not found")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete product", "error", err, "product_id", id)
		return fmt.Errorf("failed to delete product: %w", err)
	}

	s.logger.Info("Product deleted", "product_id", id)

	return nil
}

// ListProducts lists products with filters
func (s *ProductService) ListProducts(ctx context.Context, filter *repository.ProductFilter) ([]*repository.Product, int, error) {
	products, total, err := s.repo.List(ctx, filter)
	if err != nil {
		s.logger.Error("Failed to list products", "error", err)
		return nil, 0, fmt.Errorf("failed to list products: %w", err)
	}

	return products, total, nil
}

// CheckStockInput represents input for checking stock
type CheckStockInput struct {
	Items []repository.StockItem
}

// CheckStockResult represents the result of a stock check
type CheckStockResult struct {
	ProductID string
	Available bool
	Requested int
	InStock   int
}

// CheckStock checks stock availability
func (s *ProductService) CheckStock(ctx context.Context, input *CheckStockInput) (bool, []CheckStockResult, error) {
	allAvailable := true
	var results []CheckStockResult

	for _, item := range input.Items {
		product, err := s.repo.GetByID(ctx, item.ProductID)
		if err != nil || product == nil {
			results = append(results, CheckStockResult{
				ProductID: item.ProductID,
				Available: false,
				Requested: item.Quantity,
				InStock:   0,
			})
			allAvailable = false
			continue
		}

		available := product.StockQuantity >= item.Quantity
		if !available {
			allAvailable = false
		}

		results = append(results, CheckStockResult{
			ProductID: item.ProductID,
			Available: available,
			Requested: item.Quantity,
			InStock:   product.StockQuantity,
		})
	}

	return allAvailable, results, nil
}

// ReserveStock reserves stock for an order
func (s *ProductService) ReserveStock(ctx context.Context, orderID string, items []repository.StockItem) (string, error) {
	reservationID, err := s.repo.ReserveStock(ctx, orderID, items)
	if err != nil {
		s.logger.Error("Failed to reserve stock", "error", err, "order_id", orderID)
		return "", fmt.Errorf("failed to reserve stock: %w", err)
	}

	s.logger.Info("Stock reserved", "reservation_id", reservationID, "order_id", orderID)

	return reservationID, nil
}

// ReleaseStock releases reserved stock
func (s *ProductService) ReleaseStock(ctx context.Context, reservationID string) error {
	if err := s.repo.ReleaseStock(ctx, reservationID); err != nil {
		s.logger.Error("Failed to release stock", "error", err, "reservation_id", reservationID)
		return fmt.Errorf("failed to release stock: %w", err)
	}

	s.logger.Info("Stock released", "reservation_id", reservationID)

	return nil
}

// UpdateStock updates product stock
func (s *ProductService) UpdateStock(ctx context.Context, productID string, quantity int, operation string) error {
	if err := s.repo.UpdateStock(ctx, productID, quantity, operation); err != nil {
		s.logger.Error("Failed to update stock", "error", err, "product_id", productID)
		return fmt.Errorf("failed to update stock: %w", err)
	}

	s.logger.Info("Stock updated", "product_id", productID, "quantity", quantity, "operation", operation)

	return nil
}

// validateCreateInput validates product creation input
func (s *ProductService) validateCreateInput(input *CreateProductInput) error {
	if input.Name == "" {
		return fmt.Errorf("product name is required")
	}

	if input.Price.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("product price must be greater than zero")
	}

	if input.StockQuantity < 0 {
		return fmt.Errorf("stock quantity cannot be negative")
	}

	return nil
}

// generateSlug generates a URL-friendly slug from a string
func (s *ProductService) generateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)

	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")

	// Remove non-alphanumeric characters except hyphens
	reg := regexp.MustCompile("[^a-z0-9-]+")
	slug = reg.ReplaceAllString(slug, "")

	// Remove multiple consecutive hyphens
	reg = regexp.MustCompile("-+")
	slug = reg.ReplaceAllString(slug, "-")

	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")

	return slug
}

