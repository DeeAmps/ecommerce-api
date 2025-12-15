// Package handlers - Cart Handler
//
// Chapter 7: Shopping Cart
// ========================
// HTTP handlers for shopping cart operations

package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/yourusername/go-ecommerce/internal/middleware"
	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/services"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// CartHandler handles cart-related HTTP requests
type CartHandler struct {
	cartService *services.CartService
}

// NewCartHandler creates a new CartHandler
func NewCartHandler(cartService *services.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

// RegisterRoutes registers all cart routes
func (h *CartHandler) RegisterRoutes(r chi.Router) {
	r.Route("/cart", func(r chi.Router) {
		// Cart operations (works for both authenticated and guest users)
		r.Get("/", h.GetCart)
		r.Post("/items", h.AddItem)
		r.Put("/items/{productId}", h.UpdateItem)
		r.Delete("/items/{productId}", h.RemoveItem)
		r.Delete("/", h.ClearCart)
		r.Get("/summary", h.GetSummary)
		r.Post("/validate", h.ValidateForCheckout)
		
		// Merge guest cart after login (requires auth)
		r.Post("/merge", h.MergeGuestCart)
	})
}

// getCartIdentifiers extracts user ID and session ID from the request
func (h *CartHandler) getCartIdentifiers(r *http.Request) (*uuid.UUID, *string) {
	// Try to get authenticated user
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims != nil {
		return &claims.UserID, nil
	}

	// Fall back to session ID for guest users
	sessionID := r.Header.Get("X-Session-ID")
	if sessionID == "" {
		// Check for session cookie
		if cookie, err := r.Cookie("session_id"); err == nil {
			sessionID = cookie.Value
		}
	}

	if sessionID != "" {
		return nil, &sessionID
	}

	return nil, nil
}

// GetCart retrieves the current user's cart
// GET /api/v1/cart
func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID, sessionID := h.getCartIdentifiers(r)

	if userID == nil && sessionID == nil {
		// Generate a new session ID for guest
		newSessionID := uuid.New().String()
		sessionID = &newSessionID
		
		// Set session cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    newSessionID,
			Path:     "/",
			MaxAge:   7 * 24 * 60 * 60, // 7 days
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
	}

	cart, err := h.cartService.GetCart(r.Context(), userID, sessionID)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(cart.ToResponse()))
}

// AddItem adds an item to the cart
// POST /api/v1/cart/items
func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	userID, sessionID := h.getCartIdentifiers(r)

	if userID == nil && sessionID == nil {
		// Generate session for guest
		newSessionID := uuid.New().String()
		sessionID = &newSessionID
		
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    newSessionID,
			Path:     "/",
			MaxAge:   7 * 24 * 60 * 60,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
	}

	var req models.AddToCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	cart, err := h.cartService.AddItem(r.Context(), userID, sessionID, &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrProductNotFound):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Product not found")
		case errors.Is(err, services.ErrInsufficientStock):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeInsufficientStock, "Insufficient stock")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(cart.ToResponse()))
}

// UpdateItem updates the quantity of an item in the cart
// PUT /api/v1/cart/items/{productId}
func (h *CartHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	userID, sessionID := h.getCartIdentifiers(r)

	if userID == nil && sessionID == nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "No cart found")
		return
	}

	productIDStr := chi.URLParam(r, "productId")
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid product ID")
		return
	}

	var req models.UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	if validationErrors := utils.Validate(req); len(validationErrors) > 0 {
		utils.RespondValidationError(w, validationErrors)
		return
	}

	cart, err := h.cartService.UpdateItemQuantity(r.Context(), userID, sessionID, productID, req.Quantity)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrProductNotInCart):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Product not in cart")
		case errors.Is(err, services.ErrInsufficientStock):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeInsufficientStock, "Insufficient stock")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(cart.ToResponse()))
}

// RemoveItem removes an item from the cart
// DELETE /api/v1/cart/items/{productId}
func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	userID, sessionID := h.getCartIdentifiers(r)

	if userID == nil && sessionID == nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "No cart found")
		return
	}

	productIDStr := chi.URLParam(r, "productId")
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid product ID")
		return
	}

	cart, err := h.cartService.RemoveItem(r.Context(), userID, sessionID, productID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrProductNotInCart):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Product not in cart")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(cart.ToResponse()))
}

// ClearCart removes all items from the cart
// DELETE /api/v1/cart
func (h *CartHandler) ClearCart(w http.ResponseWriter, r *http.Request) {
	userID, sessionID := h.getCartIdentifiers(r)

	if userID == nil && sessionID == nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "No cart found")
		return
	}

	if err := h.cartService.ClearCart(r.Context(), userID, sessionID); err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(map[string]string{
		"message": "Cart cleared successfully",
	}))
}

// GetSummary returns the cart summary for checkout
// GET /api/v1/cart/summary
func (h *CartHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	userID, sessionID := h.getCartIdentifiers(r)

	if userID == nil && sessionID == nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "No cart found")
		return
	}

	cart, err := h.cartService.GetCart(r.Context(), userID, sessionID)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	summary, err := h.cartService.GetCartSummary(r.Context(), cart.ID)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	// Convert decimals to strings for JSON
	response := map[string]interface{}{
		"cart_id":     summary.CartID,
		"item_count":  summary.ItemCount,
		"total_items": summary.TotalItems,
		"subtotal":    summary.Subtotal.StringFixed(2),
		"tax":         summary.Tax.StringFixed(2),
		"shipping":    summary.Shipping.StringFixed(2),
		"total":       summary.Total.StringFixed(2),
		"currency":    "USD",
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(response))
}

// ValidateForCheckout validates the cart for checkout
// POST /api/v1/cart/validate
func (h *CartHandler) ValidateForCheckout(w http.ResponseWriter, r *http.Request) {
	userID, sessionID := h.getCartIdentifiers(r)

	if userID == nil && sessionID == nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "No cart found")
		return
	}

	cart, err := h.cartService.GetCart(r.Context(), userID, sessionID)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	_, warnings, err := h.cartService.ValidateCartForCheckout(r.Context(), cart.ID)
	
	response := map[string]interface{}{
		"valid":    err == nil && len(warnings) == 0,
		"warnings": warnings,
	}

	if err != nil && !errors.Is(err, services.ErrCartEmpty) {
		utils.RespondInternalError(w, err)
		return
	}

	if errors.Is(err, services.ErrCartEmpty) {
		response["valid"] = false
		response["error"] = "Cart is empty"
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(response))
}

// MergeGuestCart merges the guest cart into the user's cart after login
// POST /api/v1/cart/merge
func (h *CartHandler) MergeGuestCart(w http.ResponseWriter, r *http.Request) {
	// This endpoint requires authentication
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondUnauthorized(w, "Authentication required")
		return
	}

	// Get session ID from request
	sessionID := r.Header.Get("X-Session-ID")
	if sessionID == "" {
		if cookie, err := r.Cookie("session_id"); err == nil {
			sessionID = cookie.Value
		}
	}

	if sessionID == "" {
		// No guest cart to merge
		cart, err := h.cartService.GetCart(r.Context(), &claims.UserID, nil)
		if err != nil {
			utils.RespondInternalError(w, err)
			return
		}
		utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(cart.ToResponse()))
		return
	}

	// Merge guest cart
	cart, err := h.cartService.MergeGuestCart(r.Context(), sessionID, claims.UserID)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	// Clear the session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(cart.ToResponse()))
}

