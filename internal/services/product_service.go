// Package services - Product Service
//
// Chapter 6: Product Catalog
// ==========================
// Business logic for product management

package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/repository"
)

// Product-related errors
var (
	ErrProductNotFound   = errors.New("product not found")
	ErrProductExists     = errors.New("product already exists")
	ErrInsufficientStock = errors.New("insufficient stock")
)

// ProductService handles product business logic
type ProductService struct {
	productRepo *repository.ProductRepository
}

// NewProductService creates a new ProductService
func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{productRepo: productRepo}
}

// Create creates a new product
func (s *ProductService) Create(ctx context.Context, req *models.CreateProductRequest) (*models.Product, error) {
	// Generate slug from name if not provided
	slug := generateSlug(req.Name)

	// Parse price
	price, err := decimal.NewFromString(req.Price)
	if err != nil {
		return nil, fmt.Errorf("invalid price: %w", err)
	}

	product := &models.Product{
		Name:             req.Name,
		Slug:             slug,
		SKU:              req.SKU,
		Price:            price,
		StockQuantity:    req.StockQuantity,
		TrackInventory:   req.TrackInventory,
		AllowBackorder:   req.AllowBackorder,
		IsFeatured:       req.IsFeatured,
		Status:           models.ProductStatusDraft,
	}

	// Set optional fields
	if req.Description != "" {
		product.Description = &req.Description
	}
	if req.ShortDescription != "" {
		product.ShortDescription = &req.ShortDescription
	}
	if req.CompareAtPrice != "" {
		if cp, err := decimal.NewFromString(req.CompareAtPrice); err == nil {
			product.CompareAtPrice = &cp
		}
	}
	if req.CostPrice != "" {
		if cp, err := decimal.NewFromString(req.CostPrice); err == nil {
			product.CostPrice = &cp
		}
	}
	if req.LowStockThreshold > 0 {
		product.LowStockThreshold = &req.LowStockThreshold
	}
	if req.CategoryID != "" {
		if catID, err := uuid.Parse(req.CategoryID); err == nil {
			product.CategoryID = &catID
		}
	}
	if req.Weight != "" {
		if w, err := decimal.NewFromString(req.Weight); err == nil {
			product.Weight = &w
		}
	}
	if req.Length != "" {
		if l, err := decimal.NewFromString(req.Length); err == nil {
			product.Length = &l
		}
	}
	if req.Width != "" {
		if w, err := decimal.NewFromString(req.Width); err == nil {
			product.Width = &w
		}
	}
	if req.Height != "" {
		if h, err := decimal.NewFromString(req.Height); err == nil {
			product.Height = &h
		}
	}
	if req.MetaTitle != "" {
		product.MetaTitle = &req.MetaTitle
	}
	if req.MetaDescription != "" {
		product.MetaDescription = &req.MetaDescription
	}
	if req.Status != "" {
		product.Status = models.ProductStatus(req.Status)
	}

	// Save to database
	if err := s.productRepo.Create(ctx, product); err != nil {
		if errors.Is(err, repository.ErrDuplicateKey) {
			return nil, ErrProductExists
		}
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

// GetByID retrieves a product by ID
func (s *ProductService) GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Load images
	images, err := s.productRepo.GetProductImages(ctx, id)
	if err == nil {
		product.Images = images
	}

	return product, nil
}

// GetBySlug retrieves a product by slug
func (s *ProductService) GetBySlug(ctx context.Context, slug string) (*models.Product, error) {
	product, err := s.productRepo.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Load images
	images, err := s.productRepo.GetProductImages(ctx, product.ID)
	if err == nil {
		product.Images = images
	}

	return product, nil
}

// Update updates a product
func (s *ProductService) Update(ctx context.Context, id uuid.UUID, req *models.UpdateProductRequest) (*models.Product, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Apply updates
	if req.Name != nil {
		product.Name = *req.Name
		product.Slug = generateSlug(*req.Name)
	}
	if req.Description != nil {
		product.Description = req.Description
	}
	if req.ShortDescription != nil {
		product.ShortDescription = req.ShortDescription
	}
	if req.SKU != nil {
		product.SKU = *req.SKU
	}
	if req.Price != nil {
		if price, err := decimal.NewFromString(*req.Price); err == nil {
			product.Price = price
		}
	}
	if req.CompareAtPrice != nil {
		if cp, err := decimal.NewFromString(*req.CompareAtPrice); err == nil {
			product.CompareAtPrice = &cp
		}
	}
	if req.CostPrice != nil {
		if cp, err := decimal.NewFromString(*req.CostPrice); err == nil {
			product.CostPrice = &cp
		}
	}
	if req.StockQuantity != nil {
		product.StockQuantity = *req.StockQuantity
	}
	if req.LowStockThreshold != nil {
		product.LowStockThreshold = req.LowStockThreshold
	}
	if req.TrackInventory != nil {
		product.TrackInventory = *req.TrackInventory
	}
	if req.AllowBackorder != nil {
		product.AllowBackorder = *req.AllowBackorder
	}
	if req.CategoryID != nil {
		if catID, err := uuid.Parse(*req.CategoryID); err == nil {
			product.CategoryID = &catID
		}
	}
	if req.Status != nil {
		product.Status = models.ProductStatus(*req.Status)
	}
	if req.IsFeatured != nil {
		product.IsFeatured = *req.IsFeatured
	}

	if err := s.productRepo.Update(ctx, product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	return product, nil
}

// Delete removes a product
func (s *ProductService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.productRepo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrProductNotFound
		}
		return fmt.Errorf("failed to delete product: %w", err)
	}
	return nil
}

// List retrieves products with filtering and pagination
func (s *ProductService) List(ctx context.Context, filter *models.ProductFilter, pagination *models.Pagination) ([]*models.Product, error) {
	return s.productRepo.List(ctx, filter, pagination)
}

// GetFeatured retrieves featured products
func (s *ProductService) GetFeatured(ctx context.Context, limit int) ([]*models.Product, error) {
	return s.productRepo.GetFeaturedProducts(ctx, limit)
}

// GetByCategory retrieves products by category
func (s *ProductService) GetByCategory(ctx context.Context, categoryID uuid.UUID, pagination *models.Pagination) ([]*models.Product, error) {
	return s.productRepo.GetProductsByCategory(ctx, categoryID, pagination)
}

// Search searches for products
func (s *ProductService) Search(ctx context.Context, query string, pagination *models.Pagination) ([]*models.Product, error) {
	return s.productRepo.SearchProducts(ctx, query, pagination)
}

// UpdateStock updates product stock
func (s *ProductService) UpdateStock(ctx context.Context, id uuid.UUID, quantity int) error {
	if err := s.productRepo.UpdateStock(ctx, id, quantity); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrProductNotFound
		}
		return fmt.Errorf("failed to update stock: %w", err)
	}
	return nil
}

// DecrementStock decrements stock when an order is placed
func (s *ProductService) DecrementStock(ctx context.Context, id uuid.UUID, amount int) error {
	if err := s.productRepo.DecrementStock(ctx, id, amount); err != nil {
		return ErrInsufficientStock
	}
	return nil
}

// CheckStock verifies if requested quantity is available
func (s *ProductService) CheckStock(ctx context.Context, productID uuid.UUID, quantity int) (bool, error) {
	return s.productRepo.CheckStock(ctx, productID, quantity)
}

// AddImage adds an image to a product
func (s *ProductService) AddImage(ctx context.Context, image *models.ProductImage) error {
	// Verify product exists
	_, err := s.productRepo.GetByID(ctx, image.ProductID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrProductNotFound
		}
		return fmt.Errorf("failed to verify product: %w", err)
	}

	return s.productRepo.AddProductImage(ctx, image)
}

// DeleteImage removes an image from a product
func (s *ProductService) DeleteImage(ctx context.Context, imageID uuid.UUID) error {
	if err := s.productRepo.DeleteProductImage(ctx, imageID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrProductNotFound
		}
		return fmt.Errorf("failed to delete image: %w", err)
	}
	return nil
}

// GetLowStockProducts retrieves products below their stock threshold
func (s *ProductService) GetLowStockProducts(ctx context.Context) ([]*models.Product, error) {
	return s.productRepo.GetLowStockProducts(ctx)
}

// Helper function to generate URL-friendly slug
func generateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)

	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")

	// Remove special characters
	reg := regexp.MustCompile(`[^a-z0-9\-]`)
	slug = reg.ReplaceAllString(slug, "")

	// Remove consecutive hyphens
	reg = regexp.MustCompile(`-+`)
	slug = reg.ReplaceAllString(slug, "-")

	// Trim hyphens from start and end
	slug = strings.Trim(slug, "-")

	return slug
}

