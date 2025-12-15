// Package handlers - Payment Handler
//
// Chapter 9: Payment Integration
// ==============================
// HTTP handlers for payment operations

package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stripe/stripe-go/v76/webhook"

	"github.com/yourusername/go-ecommerce/internal/config"
	"github.com/yourusername/go-ecommerce/internal/middleware"
	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/services"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// PaymentHandler handles payment-related HTTP requests
type PaymentHandler struct {
	paymentService *services.PaymentService
	orderService   *services.OrderService
	config         *config.StripeConfig
}

// NewPaymentHandler creates a new PaymentHandler
func NewPaymentHandler(
	paymentService *services.PaymentService,
	orderService *services.OrderService,
	cfg *config.StripeConfig,
) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		orderService:   orderService,
		config:         cfg,
	}
}

// RegisterRoutes registers all payment routes
func (h *PaymentHandler) RegisterRoutes(r chi.Router) {
	r.Route("/payments", func(r chi.Router) {
		// User payment routes
		r.Post("/create-intent/{orderId}", h.CreatePaymentIntent)
		r.Get("/intent/{intentId}", h.GetPaymentIntent)
		
		// Admin routes
		r.Post("/refund/{orderId}", h.RefundPayment)
	})

	// Webhook route (no auth required, verified by signature)
	r.Post("/webhooks/stripe", h.HandleStripeWebhook)
}

// CreatePaymentIntent creates a Stripe payment intent for an order
// POST /api/v1/payments/create-intent/{orderId}
func (h *PaymentHandler) CreatePaymentIntent(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondUnauthorized(w, "Authentication required")
		return
	}

	orderIDStr := chi.URLParam(r, "orderId")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid order ID")
		return
	}

	// Verify order ownership
	if err := h.orderService.ValidateOrderOwnership(r.Context(), orderID, claims.UserID); err != nil {
		if errors.Is(err, services.ErrOrderNotFound) {
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
			return
		}
		utils.RespondInternalError(w, err)
		return
	}

	// Create payment intent
	pi, err := h.paymentService.CreatePaymentIntent(r.Context(), orderID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrOrderNotFound):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
		case errors.Is(err, services.ErrOrderAlreadyPaid):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Order already paid")
		case errors.Is(err, services.ErrInvalidAmount):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid payment amount")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(pi))
}

// GetPaymentIntent retrieves a payment intent
// GET /api/v1/payments/intent/{intentId}
func (h *PaymentHandler) GetPaymentIntent(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil {
		utils.RespondUnauthorized(w, "Authentication required")
		return
	}

	intentID := chi.URLParam(r, "intentId")
	if intentID == "" {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid intent ID")
		return
	}

	pi, err := h.paymentService.GetPaymentIntent(r.Context(), intentID)
	if err != nil {
		utils.RespondInternalError(w, err)
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(pi))
}

// RefundPayment creates a refund for an order (admin only)
// POST /api/v1/payments/refund/{orderId}
func (h *PaymentHandler) RefundPayment(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaimsFromContext(r.Context())
	if claims == nil || (claims.Role != models.RoleAdmin && claims.Role != models.RoleSuperAdmin) {
		utils.RespondForbidden(w, "Admin access required")
		return
	}

	orderIDStr := chi.URLParam(r, "orderId")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid order ID")
		return
	}

	var req struct {
		Amount string `json:"amount"` // Optional, for partial refund
		Reason string `json:"reason" validate:"required"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid request body")
		return
	}

	var amount *decimal.Decimal
	if req.Amount != "" {
		a, err := decimal.NewFromString(req.Amount)
		if err != nil {
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid amount")
			return
		}
		amount = &a
	}

	result, err := h.paymentService.RefundPayment(r.Context(), orderID, amount, req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrOrderNotFound):
			utils.RespondError(w, http.StatusNotFound, models.ErrCodeNotFound, "Order not found")
		case errors.Is(err, services.ErrPaymentNotFound):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "No payment found for this order")
		case errors.Is(err, services.ErrRefundFailed):
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Order cannot be refunded")
		default:
			utils.RespondInternalError(w, err)
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(result))
}

// HandleStripeWebhook handles Stripe webhook events
// POST /api/v1/webhooks/stripe
func (h *PaymentHandler) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	const MaxBodyBytes = int64(65536)
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)

	payload, err := io.ReadAll(r.Body)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Error reading request body")
		return
	}

	// Verify webhook signature
	sigHeader := r.Header.Get("Stripe-Signature")
	event, err := webhook.ConstructEvent(payload, sigHeader, h.config.WebhookSecret)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Invalid webhook signature")
		return
	}

	// Handle the event
	switch event.Type {
	case "payment_intent.succeeded":
		var paymentIntent struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(event.Data.Raw, &paymentIntent); err != nil {
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Error parsing webhook data")
			return
		}

		if err := h.paymentService.HandlePaymentSuccess(r.Context(), paymentIntent.ID); err != nil {
			// Log error but return 200 to prevent Stripe from retrying
			// The order will be updated when customer checks order status
			// or via a reconciliation job
		}

	case "payment_intent.payment_failed":
		var data struct {
			ID              string `json:"id"`
			LastPaymentError struct {
				Message string `json:"message"`
			} `json:"last_payment_error"`
		}
		if err := json.Unmarshal(event.Data.Raw, &data); err != nil {
			utils.RespondError(w, http.StatusBadRequest, models.ErrCodeBadRequest, "Error parsing webhook data")
			return
		}

		h.paymentService.HandlePaymentFailure(r.Context(), data.ID, data.LastPaymentError.Message)

	case "charge.refunded":
		// Handle refund confirmation
		// Update order status if needed

	case "charge.dispute.created":
		// Handle dispute - notify admin
		// Consider freezing the order

	default:
		// Unhandled event type - log for monitoring
	}

	// Return 200 to acknowledge receipt
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"received": true}`))
}

// CheckoutRequest represents a checkout session request
type CheckoutRequest struct {
	OrderID          string `json:"order_id" validate:"required,uuid"`
	PaymentMethodID  string `json:"payment_method_id"`
	SavePaymentMethod bool  `json:"save_payment_method"`
}

// CheckoutResponse represents a checkout session response
type CheckoutResponse struct {
	OrderID       string `json:"order_id"`
	OrderNumber   string `json:"order_number"`
	PaymentIntent *services.PaymentIntent `json:"payment_intent"`
	ClientSecret  string `json:"client_secret"`
	PublishableKey string `json:"publishable_key"`
}

