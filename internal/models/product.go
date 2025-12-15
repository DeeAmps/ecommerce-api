// Package models - Product Models
//
// Chapter 3: Product Entity
// =========================
// Products are the core of our e-commerce platform

package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ProductStatus represents the status of a product
type ProductStatus string

const (
	ProductStatusDraft    ProductStatus = "draft"
	ProductStatusActive   ProductStatus = "active"
	ProductStatusArchived ProductStatus = "archived"
)

// Product represents a product in the catalog
type Product struct {
	ID                uuid.UUID       `json:"id"`
	Name              string          `json:"name"`
	Slug              string          `json:"slug"`
	Description       *string         `json:"description,omitempty"`
	ShortDescription  *string         `json:"short_description,omitempty"`
	SKU               string          `json:"sku"`
	Price             decimal.Decimal `json:"price"`
	CompareAtPrice    *decimal.Decimal `json:"compare_at_price,omitempty"`
	CostPrice         *decimal.Decimal `json:"cost_price,omitempty"`
	StockQuantity     int             `json:"stock_quantity"`
	LowStockThreshold *int            `json:"low_stock_threshold,omitempty"`
	TrackInventory    bool            `json:"track_inventory"`
	AllowBackorder    bool            `json:"allow_backorder"`
	CategoryID        *uuid.UUID      `json:"category_id,omitempty"`
	Weight            *decimal.Decimal `json:"weight,omitempty"`
	Length            *decimal.Decimal `json:"length,omitempty"`
	Width             *decimal.Decimal `json:"width,omitempty"`
	Height            *decimal.Decimal `json:"height,omitempty"`
	MetaTitle         *string         `json:"meta_title,omitempty"`
	MetaDescription   *string         `json:"meta_description,omitempty"`
	Status            ProductStatus   `json:"status"`
	IsFeatured        bool            `json:"is_featured"`
	PublishedAt       *time.Time      `json:"published_at,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`

	// Relationships (loaded separately)
	Category *Category       `json:"category,omitempty"`
	Images   []ProductImage  `json:"images,omitempty"`
	Tags     []Tag           `json:"tags,omitempty"`
}

// ProductImage represents an image associated with a product
type ProductImage struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	URL       string    `json:"url"`
	AltText   *string   `json:"alt_text,omitempty"`
	SortOrder int       `json:"sort_order"`
	IsPrimary bool      `json:"is_primary"`
	CreatedAt time.Time `json:"created_at"`
}

// Tag represents a product tag
type Tag struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
}

// IsInStock checks if the product is in stock
func (p *Product) IsInStock() bool {
	if !p.TrackInventory {
		return true
	}
	return p.StockQuantity > 0 || p.AllowBackorder
}

// IsLowStock checks if the product is below the low stock threshold
func (p *Product) IsLowStock() bool {
	if !p.TrackInventory || p.LowStockThreshold == nil {
		return false
	}
	return p.StockQuantity <= *p.LowStockThreshold
}

// HasDiscount checks if the product has a compare-at price (discount)
func (p *Product) HasDiscount() bool {
	if p.CompareAtPrice == nil {
		return false
	}
	return p.CompareAtPrice.GreaterThan(p.Price)
}

// DiscountPercentage calculates the discount percentage if applicable
func (p *Product) DiscountPercentage() int {
	if !p.HasDiscount() {
		return 0
	}
	diff := p.CompareAtPrice.Sub(p.Price)
	percentage := diff.Div(*p.CompareAtPrice).Mul(decimal.NewFromInt(100))
	return int(percentage.IntPart())
}

// PrimaryImage returns the primary image or nil if none exists
func (p *Product) PrimaryImage() *ProductImage {
	for _, img := range p.Images {
		if img.IsPrimary {
			return &img
		}
	}
	if len(p.Images) > 0 {
		return &p.Images[0]
	}
	return nil
}

// CreateProductRequest represents the payload for creating a new product
type CreateProductRequest struct {
	Name              string   `json:"name" validate:"required,max=255"`
	Description       string   `json:"description,omitempty"`
	ShortDescription  string   `json:"short_description,omitempty" validate:"max=500"`
	SKU               string   `json:"sku" validate:"required,max=100"`
	Price             string   `json:"price" validate:"required,numeric,gt=0"`
	CompareAtPrice    string   `json:"compare_at_price,omitempty" validate:"omitempty,numeric,gtefield=Price"`
	CostPrice         string   `json:"cost_price,omitempty" validate:"omitempty,numeric"`
	StockQuantity     int      `json:"stock_quantity" validate:"min=0"`
	LowStockThreshold int      `json:"low_stock_threshold,omitempty" validate:"min=0"`
	TrackInventory    bool     `json:"track_inventory"`
	AllowBackorder    bool     `json:"allow_backorder"`
	CategoryID        string   `json:"category_id,omitempty" validate:"omitempty,uuid"`
	Weight            string   `json:"weight,omitempty" validate:"omitempty,numeric"`
	Length            string   `json:"length,omitempty" validate:"omitempty,numeric"`
	Width             string   `json:"width,omitempty" validate:"omitempty,numeric"`
	Height            string   `json:"height,omitempty" validate:"omitempty,numeric"`
	MetaTitle         string   `json:"meta_title,omitempty" validate:"max=255"`
	MetaDescription   string   `json:"meta_description,omitempty"`
	Status            string   `json:"status,omitempty" validate:"omitempty,oneof=draft active archived"`
	IsFeatured        bool     `json:"is_featured"`
	Tags              []string `json:"tags,omitempty"`
}

// UpdateProductRequest represents the payload for updating a product
type UpdateProductRequest struct {
	Name              *string  `json:"name,omitempty" validate:"omitempty,max=255"`
	Description       *string  `json:"description,omitempty"`
	ShortDescription  *string  `json:"short_description,omitempty" validate:"omitempty,max=500"`
	SKU               *string  `json:"sku,omitempty" validate:"omitempty,max=100"`
	Price             *string  `json:"price,omitempty" validate:"omitempty,numeric,gt=0"`
	CompareAtPrice    *string  `json:"compare_at_price,omitempty" validate:"omitempty,numeric"`
	CostPrice         *string  `json:"cost_price,omitempty" validate:"omitempty,numeric"`
	StockQuantity     *int     `json:"stock_quantity,omitempty" validate:"omitempty,min=0"`
	LowStockThreshold *int     `json:"low_stock_threshold,omitempty" validate:"omitempty,min=0"`
	TrackInventory    *bool    `json:"track_inventory,omitempty"`
	AllowBackorder    *bool    `json:"allow_backorder,omitempty"`
	CategoryID        *string  `json:"category_id,omitempty" validate:"omitempty,uuid"`
	Weight            *string  `json:"weight,omitempty" validate:"omitempty,numeric"`
	Length            *string  `json:"length,omitempty" validate:"omitempty,numeric"`
	Width             *string  `json:"width,omitempty" validate:"omitempty,numeric"`
	Height            *string  `json:"height,omitempty" validate:"omitempty,numeric"`
	MetaTitle         *string  `json:"meta_title,omitempty" validate:"omitempty,max=255"`
	MetaDescription   *string  `json:"meta_description,omitempty"`
	Status            *string  `json:"status,omitempty" validate:"omitempty,oneof=draft active archived"`
	IsFeatured        *bool    `json:"is_featured,omitempty"`
	Tags              []string `json:"tags,omitempty"`
}

// ProductFilter represents filtering options for product queries
type ProductFilter struct {
	CategoryID  *uuid.UUID     `json:"category_id,omitempty"`
	Status      *ProductStatus `json:"status,omitempty"`
	IsFeatured  *bool          `json:"is_featured,omitempty"`
	InStock     *bool          `json:"in_stock,omitempty"`
	MinPrice    *decimal.Decimal `json:"min_price,omitempty"`
	MaxPrice    *decimal.Decimal `json:"max_price,omitempty"`
	Search      string         `json:"search,omitempty"`
	Tags        []string       `json:"tags,omitempty"`
}

