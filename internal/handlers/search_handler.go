// Package handlers - Search Handler
//
// Chapter 12: Search with Elasticsearch
// =====================================
// HTTP handlers for search operations

package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/search"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// SearchHandler handles search-related HTTP requests
type SearchHandler struct {
	searchService *search.SearchService
}

// NewSearchHandler creates a new SearchHandler
func NewSearchHandler(searchService *search.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

// RegisterRoutes registers all search routes
func (h *SearchHandler) RegisterRoutes(r chi.Router) {
	r.Route("/search", func(r chi.Router) {
		r.Get("/products", h.SearchProducts)
		r.Get("/autocomplete", h.Autocomplete)
		r.Get("/popular", h.PopularSearches)
		
		// Admin routes
		r.Post("/reindex", h.Reindex)
		r.Get("/analytics", h.GetAnalytics)
	})
}

// SearchProducts searches for products
// GET /api/v1/search/products?q=iphone&category=xxx&min_price=100&max_price=500&brand=Apple&in_stock=true&sort=price&order=asc&page=1&page_size=20
func (h *SearchHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	req := &search.SearchRequest{
		Query:    query.Get("q"),
		Page:     1,
		PageSize: 20,
	}

	// Parse category
	if categoryID := query.Get("category"); categoryID != "" {
		req.CategoryID = &categoryID
	}

	// Parse price range
	if minPrice := query.Get("min_price"); minPrice != "" {
		if price, err := strconv.ParseFloat(minPrice, 64); err == nil {
			req.MinPrice = &price
		}
	}
	if maxPrice := query.Get("max_price"); maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			req.MaxPrice = &price
		}
	}

	// Parse in_stock filter
	if inStock := query.Get("in_stock"); inStock == "true" {
		t := true
		req.InStock = &t
	}

	// Parse brands (comma-separated)
	if brands := query.Get("brand"); brands != "" {
		req.Brand = strings.Split(brands, ",")
	}

	// Parse tags (comma-separated)
	if tags := query.Get("tags"); tags != "" {
		req.Tags = strings.Split(tags, ",")
	}

	// Parse sorting
	req.SortBy = query.Get("sort")
	req.SortOrder = query.Get("order")

	// Parse pagination
	if page := query.Get("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			req.Page = p
		}
	}
	if pageSize := query.Get("page_size"); pageSize != "" {
		if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 100 {
			req.PageSize = ps
		}
	}

	// Execute search
	result, err := h.searchService.SearchProducts(r.Context(), req)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(result))
}

// Autocomplete returns autocomplete suggestions
// GET /api/v1/search/autocomplete?q=iph
func (h *SearchHandler) Autocomplete(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse([]string{}))
		return
	}

	suggestions, err := h.searchService.Autocomplete(r.Context(), query)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(suggestions))
}

// PopularSearches returns popular search terms
// GET /api/v1/search/popular
func (h *SearchHandler) PopularSearches(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}

	searches, err := h.searchService.PopularSearches(r.Context(), limit)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(searches))
}

// Reindex triggers a full reindex of all products (admin only)
// POST /api/v1/search/reindex
func (h *SearchHandler) Reindex(w http.ResponseWriter, r *http.Request) {
	// TODO: Add admin authentication check

	// Start reindex in background
	go func() {
		ctx := r.Context()
		h.searchService.ReindexAll(ctx)
	}()

	utils.RespondJSON(w, http.StatusAccepted, models.NewSuccessResponse(map[string]string{
		"message": "Reindex started in background",
	}))
}

// GetAnalytics returns search analytics (admin only)
// GET /api/v1/search/analytics
func (h *SearchHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	// TODO: Add admin authentication check

	analytics, err := h.searchService.GetAnalytics(r.Context())
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(analytics))
}

