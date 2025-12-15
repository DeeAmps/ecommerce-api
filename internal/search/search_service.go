// Package search - Search Service
//
// Chapter 12: Search with Elasticsearch
// =====================================
// High-level search operations

package search

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/repository"
)

// SearchService provides search functionality
type SearchService struct {
	es          *ElasticsearchClient
	productRepo *repository.ProductRepository
}

// NewSearchService creates a new SearchService
func NewSearchService(es *ElasticsearchClient, productRepo *repository.ProductRepository) *SearchService {
	return &SearchService{
		es:          es,
		productRepo: productRepo,
	}
}

// Initialize creates the search indexes
func (s *SearchService) Initialize(ctx context.Context) error {
	return s.es.CreateProductIndex(ctx)
}

// SearchProducts searches for products
func (s *SearchService) SearchProducts(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	// Set defaults
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	return s.es.SearchProducts(ctx, req)
}

// Autocomplete returns product name suggestions
func (s *SearchService) Autocomplete(ctx context.Context, query string) ([]string, error) {
	if query == "" {
		return []string{}, nil
	}
	return s.es.Autocomplete(ctx, query, 10)
}

// IndexProduct indexes or updates a product in Elasticsearch
func (s *SearchService) IndexProduct(ctx context.Context, productID uuid.UUID) error {
	// Get product from database
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return fmt.Errorf("failed to get product: %w", err)
	}

	// Convert to search document
	doc := s.productToDocument(product)

	// Index in Elasticsearch
	return s.es.IndexProduct(ctx, doc)
}

// RemoveProduct removes a product from the search index
func (s *SearchService) RemoveProduct(ctx context.Context, productID uuid.UUID) error {
	return s.es.DeleteProduct(ctx, productID)
}

// ReindexAll reindexes all products (for initial sync or recovery)
func (s *SearchService) ReindexAll(ctx context.Context) error {
	// Get all active products
	pagination := &models.Pagination{Page: 1, PageSize: 100}
	activeStatus := models.ProductStatusActive
	filter := &models.ProductFilter{Status: &activeStatus}
	
	for {
		products, err := s.productRepo.List(ctx, filter, pagination)
		if err != nil {
			return fmt.Errorf("failed to list products: %w", err)
		}

		if len(products) == 0 {
			break
		}

		// Convert to documents
		docs := make([]*ProductDocument, len(products))
		for i, product := range products {
			docs[i] = s.productToDocument(product)
		}

		// Bulk index
		if err := s.es.BulkIndexProducts(ctx, docs); err != nil {
			return fmt.Errorf("failed to bulk index: %w", err)
		}

		if len(products) < pagination.PageSize {
			break
		}
		pagination.Page++
	}

	return nil
}

// productToDocument converts a Product model to a search document
func (s *SearchService) productToDocument(product *models.Product) *ProductDocument {
	priceFloat, _ := product.Price.Float64()
	
	doc := &ProductDocument{
		ID:            product.ID.String(),
		Name:          product.Name,
		Slug:          product.Slug,
		SKU:           product.SKU,
		Price:         priceFloat,
		StockQuantity: product.StockQuantity,
		InStock:       product.IsInStock(),
		Status:        string(product.Status),
		Rating:        0, // Not in current model
		ReviewCount:   0, // Not in current model
		CreatedAt:     product.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     product.UpdatedAt.Format(time.RFC3339),
	}

	if product.Description != nil {
		doc.Description = *product.Description
	}

	if product.ShortDescription != nil {
		doc.ShortDescription = *product.ShortDescription
	}

	if product.CompareAtPrice != nil {
		priceFloat, _ := product.CompareAtPrice.Float64()
		doc.CompareAtPrice = &priceFloat
	}

	if product.CategoryID != nil {
		doc.CategoryID = product.CategoryID.String()
	}

	if product.Category != nil {
		doc.CategoryName = product.Category.Name
		// Build category path
		doc.CategoryPath = []string{product.Category.Name}
	}

	// Convert tags to string slice
	if len(product.Tags) > 0 {
		tags := make([]string, len(product.Tags))
		for i, tag := range product.Tags {
			tags[i] = tag.Name
		}
		doc.Tags = tags
	}

	// Get primary image
	if primary := product.PrimaryImage(); primary != nil {
		doc.ImageURL = primary.URL
	}

	return doc
}

// ============================================================
// SYNC OPERATIONS
// ============================================================

// SyncProduct syncs a single product to the search index
// Called after product create/update
func (s *SearchService) SyncProduct(ctx context.Context, product *models.Product) error {
	if product.Status != models.ProductStatusActive {
		// Remove inactive products from search
		return s.es.DeleteProduct(ctx, product.ID)
	}

	doc := s.productToDocument(product)
	return s.es.IndexProduct(ctx, doc)
}

// DeleteFromIndex removes a product from the search index
// Called after product delete
func (s *SearchService) DeleteFromIndex(ctx context.Context, productID uuid.UUID) error {
	return s.es.DeleteProduct(ctx, productID)
}

// ============================================================
// POPULAR SEARCHES
// ============================================================

// PopularSearches returns popular search terms
// In production, you'd track this in Redis or a database
func (s *SearchService) PopularSearches(ctx context.Context, limit int) ([]string, error) {
	// Placeholder - in production, track and return popular searches
	return []string{
		"iphone",
		"laptop",
		"headphones",
		"camera",
		"watch",
	}, nil
}

// ============================================================
// SEARCH ANALYTICS
// ============================================================

// SearchAnalytics represents search analytics data
type SearchAnalytics struct {
	TotalSearches   int64            `json:"total_searches"`
	UniqueSearches  int64            `json:"unique_searches"`
	ZeroResults     int64            `json:"zero_results"`
	TopSearches     []SearchTerm     `json:"top_searches"`
	TopZeroResults  []SearchTerm     `json:"top_zero_results"`
}

// SearchTerm represents a search term with count
type SearchTerm struct {
	Term  string `json:"term"`
	Count int64  `json:"count"`
}

// GetAnalytics returns search analytics
func (s *SearchService) GetAnalytics(ctx context.Context) (*SearchAnalytics, error) {
	// Placeholder - in production, track and return analytics
	return &SearchAnalytics{
		TotalSearches:  1000,
		UniqueSearches: 500,
		ZeroResults:    50,
		TopSearches: []SearchTerm{
			{Term: "iphone", Count: 150},
			{Term: "laptop", Count: 120},
			{Term: "headphones", Count: 80},
		},
		TopZeroResults: []SearchTerm{
			{Term: "nonexistent", Count: 10},
		},
	}, nil
}

