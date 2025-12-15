// Package handlers - Product Handler
//
// Chapter 6: Product Catalog
// ==========================
// HTTP handlers for product operations

package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/services"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// ProductHandler handles product-related HTTP requests
type ProductHandler struct {
	productService *services.ProductService
}

// NewProductHandler creates a new ProductHandler
func NewProductHandler(productService *services.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

// RegisterRoutes registers all product routes
func (h *ProductHandler) RegisterRoutes(r chi.Router) {
	r.Route("/products", func(r chi.Router) {
		// Public routes
		r.Get("/", h.List)
		r.Get("/featured", h.GetFeatured)
		r.Get("/search", h.Search)
		r.Get("/{idOrSlug}", h.GetByIDOrSlug)
		r.Get("/category/{categoryId}", h.GetByCategory)

		// Admin routes (protected in router setup)
		r.Post("/", h.Create)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
		r.Post("/{id}/images", h.AddImage)
		r.Delete("/{id}/images/{imageId}", h.DeleteImage)
		r.Patch("/{id}/stock", h.UpdateStock)
	})
}

// Create handles product creation
// POST /api/v1/products
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	product, err := h.productService.Create(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrProductExists):
			utils.RespondError(w, http.StatusConflict, models.ErrCodeConflict, "Product with this slug or SKU already exists")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusCreated, models.NewSuccessResponse(product))
}

// GetByIDOrSlug retrieves a product by ID or slug
// GET /api/v1/products/{idOrSlug}
func (h *ProductHandler) GetByIDOrSlug(w http.ResponseWriter, r *http.Request) {
	idOrSlug := chi.URLParam(r, "idOrSlug")

	var product *models.Product
	var err error

	// Try parsing as UUID first
	if id, parseErr := uuid.Parse(idOrSlug); parseErr == nil {
		product, err = h.productService.GetByID(r.Context(), id)
	} else {
		// Treat as slug
		product, err = h.productService.GetBySlug(r.Context(), idOrSlug)
	}

	if err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Product not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(product))
}

// Update updates a product
// PUT /api/v1/products/{id}
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid product ID")
		return
	}

	var req models.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	product, err := h.productService.Update(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Product not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(product))
}

// Delete removes a product
// DELETE /api/v1/products/{id}
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid product ID")
		return
	}

	if err := h.productService.Delete(r.Context(), id); err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Product not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "Product deleted successfully",
	}))
}

// List returns a paginated list of products
// GET /api/v1/products?page=1&page_size=20&category_id=xxx&status=active&min_price=10&max_price=100
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	// Parse pagination
	pagination := models.DefaultPagination()

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			pagination.Page = page
		}
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 && pageSize <= 100 {
			pagination.PageSize = pageSize
		}
	}

	// Parse filters
	filter := &models.ProductFilter{}

	if categoryID := r.URL.Query().Get("category_id"); categoryID != "" {
		if id, err := uuid.Parse(categoryID); err == nil {
			filter.CategoryID = &id
		}
	}

	if status := r.URL.Query().Get("status"); status != "" {
		s := models.ProductStatus(status)
		filter.Status = &s
	}

	if featured := r.URL.Query().Get("featured"); featured == "true" {
		f := true
		filter.IsFeatured = &f
	}

	if inStock := r.URL.Query().Get("in_stock"); inStock == "true" {
		s := true
		filter.InStock = &s
	}

	products, err := h.productService.List(r.Context(), filter, pagination)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(
		models.NewPaginatedResponse(products, pagination),
	))
}

// GetFeatured returns featured products
// GET /api/v1/products/featured?limit=10
func (h *ProductHandler) GetFeatured(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	products, err := h.productService.GetFeatured(r.Context(), limit)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(products))
}

// GetByCategory returns products in a category
// GET /api/v1/products/category/{categoryId}
func (h *ProductHandler) GetByCategory(w http.ResponseWriter, r *http.Request) {
	categoryIDStr := chi.URLParam(r, "categoryId")
	categoryID, err := uuid.Parse(categoryIDStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid category ID")
		return
	}

	pagination := models.DefaultPagination()
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			pagination.Page = page
		}
	}

	products, err := h.productService.GetByCategory(r.Context(), categoryID, pagination)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(
		models.NewPaginatedResponse(products, pagination),
	))
}

// Search searches for products
// GET /api/v1/products/search?q=keyword
func (h *ProductHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Search query is required")
		return
	}

	pagination := models.DefaultPagination()
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			pagination.Page = page
		}
	}

	products, err := h.productService.Search(r.Context(), query, pagination)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(
		models.NewPaginatedResponse(products, pagination),
	))
}

// AddImage adds an image to a product
// POST /api/v1/products/{id}/images
func (h *ProductHandler) AddImage(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid product ID")
		return
	}

	var req struct {
		URL       string `json:"url" validate:"required,url"`
		AltText   string `json:"alt_text"`
		SortOrder int    `json:"sort_order"`
		IsPrimary bool   `json:"is_primary"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	image := &models.ProductImage{
		ProductID: id,
		URL:       req.URL,
		AltText:   &req.AltText,
		SortOrder: req.SortOrder,
		IsPrimary: req.IsPrimary,
	}

	if err := h.productService.AddImage(r.Context(), image); err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Product not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusCreated, models.NewSuccessResponse(image))
}

// DeleteImage removes an image from a product
// DELETE /api/v1/products/{id}/images/{imageId}
func (h *ProductHandler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	imageIDStr := chi.URLParam(r, "imageId")
	imageID, err := uuid.Parse(imageIDStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid image ID")
		return
	}

	if err := h.productService.DeleteImage(r.Context(), imageID); err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Image not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "Image deleted successfully",
	}))
}

// UpdateStock updates product stock
// PATCH /api/v1/products/{id}/stock
func (h *ProductHandler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid product ID")
		return
	}

	var req struct {
		Quantity int `json:"quantity" validate:"min=0"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if err := h.productService.UpdateStock(r.Context(), id, req.Quantity); err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Product not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "Stock updated successfully",
	}))
}

