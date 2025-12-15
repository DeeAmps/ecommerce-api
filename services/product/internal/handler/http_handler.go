// Package handler provides HTTP and gRPC handlers for the Product Service
//
// Chapter 22: Product Service
// ============================
// HTTP handler implementation (REST gateway)

package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
	"github.com/yourusername/go-ecommerce/services/product/internal/repository"
	"github.com/yourusername/go-ecommerce/services/product/internal/service"
)

// HTTPHandler handles HTTP requests for the Product Service
type HTTPHandler struct {
	svc    *service.ProductService
	logger *slog.Logger
}

// NewHTTPHandler creates a new HTTP handler
func NewHTTPHandler(svc *service.ProductService, logger *slog.Logger) *HTTPHandler {
	return &HTTPHandler{
		svc:    svc,
		logger: logger,
	}
}

// RegisterRoutes registers HTTP routes
func (h *HTTPHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1/products", func(r chi.Router) {
		r.Get("/", h.ListProducts)
		r.Post("/", h.CreateProduct)
		r.Get("/{id}", h.GetProduct)
		r.Put("/{id}", h.UpdateProduct)
		r.Delete("/{id}", h.DeleteProduct)
		r.Post("/check-stock", h.CheckStock)
		r.Post("/reserve-stock", h.ReserveStock)
		r.Post("/release-stock", h.ReleaseStock)
	})

	// Health check
	r.Get("/health", h.HealthCheck)
	r.Get("/ready", h.ReadinessCheck)
}

// Response helpers
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func (h *HTTPHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(&Response{
		Success: status >= 200 && status < 300,
		Data:    data,
	})
}

func (h *HTTPHandler) writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(&Response{
		Success: false,
		Error:   message,
	})
}

// HTTPCreateProductRequest represents the request body for creating a product
type HTTPCreateProductRequest struct {
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	ShortDescription string   `json:"short_description"`
	SKU              string   `json:"sku"`
	Price            string   `json:"price"`
	CompareAtPrice   string   `json:"compare_at_price"`
	StockQuantity    int      `json:"stock_quantity"`
	CategoryID       string   `json:"category_id"`
	Status           string   `json:"status"`
	IsFeatured       bool     `json:"is_featured"`
	Tags             []string `json:"tags"`
}

// CreateProduct handles product creation
func (h *HTTPHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req HTTPCreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	price, err := decimal.NewFromString(req.Price)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid price format")
		return
	}

	var compareAtPrice decimal.Decimal
	if req.CompareAtPrice != "" {
		compareAtPrice, err = decimal.NewFromString(req.CompareAtPrice)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid compare_at_price format")
			return
		}
	}

	input := &service.CreateProductInput{
		Name:             req.Name,
		Description:      req.Description,
		ShortDescription: req.ShortDescription,
		SKU:              req.SKU,
		Price:            price,
		CompareAtPrice:   compareAtPrice,
		StockQuantity:    req.StockQuantity,
		CategoryID:       req.CategoryID,
		Status:           req.Status,
		IsFeatured:       req.IsFeatured,
		Tags:             req.Tags,
	}

	product, err := h.svc.CreateProduct(r.Context(), input)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, product)
}

// GetProduct handles getting a product by ID
func (h *HTTPHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "product ID is required")
		return
	}

	product, err := h.svc.GetProduct(r.Context(), id)
	if err != nil {
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, product)
}

// HTTPUpdateProductRequest represents the request body for updating a product
type HTTPUpdateProductRequest struct {
	Name             *string  `json:"name"`
	Description      *string  `json:"description"`
	ShortDescription *string  `json:"short_description"`
	SKU              *string  `json:"sku"`
	Price            *string  `json:"price"`
	CompareAtPrice   *string  `json:"compare_at_price"`
	StockQuantity    *int     `json:"stock_quantity"`
	CategoryID       *string  `json:"category_id"`
	Status           *string  `json:"status"`
	IsFeatured       *bool    `json:"is_featured"`
	Tags             []string `json:"tags"`
}

// UpdateProduct handles updating a product
func (h *HTTPHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "product ID is required")
		return
	}

	var req HTTPUpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input := &service.UpdateProductInput{
		ID:               id,
		Name:             req.Name,
		Description:      req.Description,
		ShortDescription: req.ShortDescription,
		SKU:              req.SKU,
		StockQuantity:    req.StockQuantity,
		CategoryID:       req.CategoryID,
		Status:           req.Status,
		IsFeatured:       req.IsFeatured,
		Tags:             req.Tags,
	}

	if req.Price != nil {
		price, err := decimal.NewFromString(*req.Price)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid price format")
			return
		}
		input.Price = &price
	}

	if req.CompareAtPrice != nil {
		compareAtPrice, err := decimal.NewFromString(*req.CompareAtPrice)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid compare_at_price format")
			return
		}
		input.CompareAtPrice = &compareAtPrice
	}

	product, err := h.svc.UpdateProduct(r.Context(), input)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, product)
}

// DeleteProduct handles deleting a product
func (h *HTTPHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "product ID is required")
		return
	}

	err := h.svc.DeleteProduct(r.Context(), id)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// ListProducts handles listing products with filters
func (h *HTTPHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(query.Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	filter := &repository.ProductFilter{
		CategoryID: query.Get("category_id"),
		Status:     query.Get("status"),
		Search:     query.Get("search"),
		InStock:    query.Get("in_stock") == "true",
		Page:       page,
		PageSize:   pageSize,
	}

	if minPrice := query.Get("min_price"); minPrice != "" {
		if price, err := decimal.NewFromString(minPrice); err == nil {
			filter.MinPrice = &price
		}
	}

	if maxPrice := query.Get("max_price"); maxPrice != "" {
		if price, err := decimal.NewFromString(maxPrice); err == nil {
			filter.MaxPrice = &price
		}
	}

	if featured := query.Get("is_featured"); featured != "" {
		f := featured == "true"
		filter.IsFeatured = &f
	}

	products, total, err := h.svc.ListProducts(r.Context(), filter)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"products":  products,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// HTTPCheckStockRequest represents the request body for checking stock
type HTTPCheckStockRequest struct {
	Items []struct {
		ProductID string `json:"product_id"`
		Quantity  int    `json:"quantity"`
	} `json:"items"`
}

// CheckStock handles checking stock availability
func (h *HTTPHandler) CheckStock(w http.ResponseWriter, r *http.Request) {
	var req HTTPCheckStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	items := make([]repository.StockItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = repository.StockItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	available, results, err := h.svc.CheckStock(r.Context(), &service.CheckStockInput{Items: items})
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"available": available,
		"results":   results,
	})
}

// HTTPReserveStockRequest represents the request body for reserving stock
type HTTPReserveStockRequest struct {
	OrderID string `json:"order_id"`
	Items   []struct {
		ProductID string `json:"product_id"`
		Quantity  int    `json:"quantity"`
	} `json:"items"`
}

// ReserveStock handles reserving stock for an order
func (h *HTTPHandler) ReserveStock(w http.ResponseWriter, r *http.Request) {
	var req HTTPReserveStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	items := make([]repository.StockItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = repository.StockItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	reservationID, err := h.svc.ReserveStock(r.Context(), req.OrderID, items)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]string{
		"reservation_id": reservationID,
	})
}

// HTTPReleaseStockRequest represents the request body for releasing stock
type HTTPReleaseStockRequest struct {
	ReservationID string `json:"reservation_id"`
}

// ReleaseStock handles releasing reserved stock
func (h *HTTPHandler) ReleaseStock(w http.ResponseWriter, r *http.Request) {
	var req HTTPReleaseStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.svc.ReleaseStock(r.Context(), req.ReservationID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]bool{"released": true})
}

// HealthCheck handles health check requests
func (h *HTTPHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

// ReadinessCheck handles readiness check requests
func (h *HTTPHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

