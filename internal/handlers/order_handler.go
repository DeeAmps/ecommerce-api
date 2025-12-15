// Package handlers - Order Handler
//
// Chapter 8: Order Processing
// ===========================
// HTTP handlers for order operations

package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/yourusername/go-ecommerce/internal/middleware"
	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/services"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// OrderHandler handles order-related HTTP requests
type OrderHandler struct {
	orderService *services.OrderService
}

// NewOrderHandler creates a new OrderHandler
func NewOrderHandler(orderService *services.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// RegisterRoutes registers all order routes
func (h *OrderHandler) RegisterRoutes(r chi.Router) {
	r.Route("/orders", func(r chi.Router) {
		// User routes (require auth)
		r.Post("/", h.Create)
		r.Get("/", h.ListUserOrders)
		r.Get("/{idOrNumber}", h.GetByIDOrNumber)
		r.Post("/{id}/cancel", h.Cancel)
		r.Get("/{id}/history", h.GetStatusHistory)
		
		// Admin routes
		r.Get("/admin/all", h.ListAllOrders)
		r.Get("/admin/stats", h.GetStats)
		r.Patch("/{id}/status", h.UpdateStatus)
	})
}

// Create creates a new order from the user's cart
// POST /api/v1/orders
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondUnauthorized(w, "Authentication required")
		return
	}

	var req models.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	order, err := h.orderService.CreateFromCart(r.Context(), claims.UserID, &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrCartNotFound):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Cart not found")
		case errors.Is(err, services.ErrCartEmpty):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Cart is empty")
		case errors.Is(err, services.ErrAddressNotFound):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Address not found")
		case errors.Is(err, services.ErrInsufficientStock):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeInsufficientStock, "Insufficient stock for one or more items")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusCreated, models.NewSuccessResponse(order))
}

// GetByIDOrNumber retrieves an order by ID or order number
// GET /api/v1/orders/{idOrNumber}
func (h *OrderHandler) GetByIDOrNumber(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondUnauthorized(w, "Authentication required")
		return
	}

	idOrNumber := chi.URLParam(r, "idOrNumber")

	var order *models.Order
	var err error

	// Try parsing as UUID first
	if id, parseErr := uuid.Parse(idOrNumber); parseErr == nil {
		order, err = h.orderService.GetByID(r.Context(), id)
	} else {
		// Treat as order number
		order, err = h.orderService.GetByOrderNumber(r.Context(), idOrNumber)
	}

	if err != nil {
		if errors.Is(err, services.ErrOrderNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	// Verify ownership (unless admin)
	if claims.Role != models.RoleAdmin && claims.Role != models.RoleSuperAdmin {
		if order.UserID != claims.UserID {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
			return
		}
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(order))
}

// ListUserOrders lists orders for the current user
// GET /api/v1/orders?page=1&page_size=10
func (h *OrderHandler) ListUserOrders(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondUnauthorized(w, "Authentication required")
		return
	}

	pagination := models.DefaultPagination()
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			pagination.Page = page
		}
	}
	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 && pageSize <= 50 {
			pagination.PageSize = pageSize
		}
	}

	orders, err := h.orderService.GetUserOrders(r.Context(), claims.UserID, pagination)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(
		models.NewPaginatedResponse(orders, pagination),
	))
}

// ListAllOrders lists all orders (admin only)
// GET /api/v1/orders/admin/all
func (h *OrderHandler) ListAllOrders(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil || (claims.Role != models.RoleAdmin && claims.Role != models.RoleSuperAdmin) {
		utils.RespondForbidden(w, "Admin access required")
		return
	}

	pagination := models.DefaultPagination()
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			pagination.Page = page
		}
	}

	// Build filter from query params
	filter := &models.OrderFilter{}
	if status := r.URL.Query().Get("status"); status != "" {
		s := models.OrderStatus(status)
		filter.Status = &s
	}
	if paymentStatus := r.URL.Query().Get("payment_status"); paymentStatus != "" {
		ps := models.PaymentStatus(paymentStatus)
		filter.PaymentStatus = &ps
	}
	if search := r.URL.Query().Get("search"); search != "" {
		filter.Search = search
	}

	orders, err := h.orderService.List(r.Context(), filter, pagination)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(
		models.NewPaginatedResponse(orders, pagination),
	))
}

// UpdateStatus updates the order status (admin only)
// PATCH /api/v1/orders/{id}/status
func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil || (claims.Role != models.RoleAdmin && claims.Role != models.RoleSuperAdmin) {
		utils.RespondForbidden(w, "Admin access required")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid order ID")
		return
	}

	var req models.UpdateOrderStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	order, err := h.orderService.UpdateStatus(r.Context(), id, &req, &claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrOrderNotFound):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
		case errors.Is(err, services.ErrInvalidOrderStatus):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid status transition")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(order))
}

// Cancel cancels an order
// POST /api/v1/orders/{id}/cancel
func (h *OrderHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondUnauthorized(w, "Authentication required")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid order ID")
		return
	}

	// Verify ownership
	if err := h.orderService.ValidateOrderOwnership(r.Context(), id, claims.UserID); err != nil {
		if errors.Is(err, services.ErrOrderNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	reason := "Customer requested cancellation"
	if req.Reason != "" {
		reason = req.Reason
	}

	if err := h.orderService.CancelOrder(r.Context(), id, reason); err != nil {
		switch {
		case errors.Is(err, services.ErrOrderNotFound):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
		case errors.Is(err, services.ErrOrderCannotCancel):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Order cannot be cancelled")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "Order cancelled successfully",
	}))
}

// GetStatusHistory retrieves the status history for an order
// GET /api/v1/orders/{id}/history
func (h *OrderHandler) GetStatusHistory(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondUnauthorized(w, "Authentication required")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid order ID")
		return
	}

	// Verify ownership (unless admin)
	if claims.Role != models.RoleAdmin && claims.Role != models.RoleSuperAdmin {
		if err := h.orderService.ValidateOrderOwnership(r.Context(), id, claims.UserID); err != nil {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
			return
		}
	}

	history, err := h.orderService.GetStatusHistory(r.Context(), id)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(history))
}

// GetStats returns order statistics (admin only)
// GET /api/v1/orders/admin/stats
func (h *OrderHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil || (claims.Role != models.RoleAdmin && claims.Role != models.RoleSuperAdmin) {
		utils.RespondForbidden(w, "Admin access required")
		return
	}

	stats, err := h.orderService.GetOrderStats(r.Context(), nil)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	response := map[string]interface{}{
		"total_orders":       stats.TotalOrders,
		"total_revenue":      stats.TotalRevenue.StringFixed(2),
		"pending_orders":     stats.PendingOrders,
		"processing_orders":  stats.ProcessingOrders,
		"shipped_orders":     stats.ShippedOrders,
		"delivered_orders":   stats.DeliveredOrders,
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(response))
}

