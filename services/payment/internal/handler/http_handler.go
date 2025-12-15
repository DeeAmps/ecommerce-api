// Package handler provides HTTP handlers for the Payment Service
//
// Chapter 24: Payment Service
// ============================
// HTTP handler with webhook support

package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
	"github.com/yourusername/go-ecommerce/services/payment/internal/repository"
	"github.com/yourusername/go-ecommerce/services/payment/internal/service"
)

// HTTPHandler handles HTTP requests for the Payment Service
type HTTPHandler struct {
	svc           *service.PaymentService
	webhookSecret string
	logger        *slog.Logger
}

// NewHTTPHandler creates a new HTTP handler
func NewHTTPHandler(svc *service.PaymentService, webhookSecret string, logger *slog.Logger) *HTTPHandler {
	return &HTTPHandler{
		svc:           svc,
		webhookSecret: webhookSecret,
		logger:        logger,
	}
}

// RegisterRoutes registers HTTP routes
func (h *HTTPHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1/payments", func(r chi.Router) {
		r.Post("/intents", h.CreatePaymentIntent)
		r.Get("/intents/{id}", h.GetPaymentIntent)
		r.Post("/intents/{id}/confirm", h.ConfirmPayment)
		r.Post("/intents/{id}/capture", h.CapturePayment)
		r.Post("/intents/{id}/cancel", h.CancelPaymentIntent)
		r.Get("/{id}", h.GetPayment)
		r.Get("/", h.ListPayments)
		r.Post("/{id}/refund", h.RefundPayment)
	})

	// Webhook endpoint - no authentication as it's validated via signature
	r.Post("/webhooks/stripe", h.HandleStripeWebhook)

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

// CreatePaymentIntentRequest represents the request body
type CreatePaymentIntentRequest struct {
	OrderID        string            `json:"order_id"`
	CustomerID     string            `json:"customer_id"`
	Amount         string            `json:"amount"`
	Currency       string            `json:"currency"`
	PaymentMethod  string            `json:"payment_method"`
	IdempotencyKey string            `json:"idempotency_key"`
	Metadata       map[string]string `json:"metadata"`
}

// CreatePaymentIntent handles creating a payment intent
func (h *HTTPHandler) CreatePaymentIntent(w http.ResponseWriter, r *http.Request) {
	var req CreatePaymentIntentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid amount format")
		return
	}

	input := &service.CreatePaymentIntentInput{
		OrderID:        req.OrderID,
		CustomerID:     req.CustomerID,
		Amount:         amount,
		Currency:       req.Currency,
		PaymentMethod:  req.PaymentMethod,
		IdempotencyKey: req.IdempotencyKey,
		Metadata:       req.Metadata,
	}

	result, err := h.svc.CreatePaymentIntent(r.Context(), input)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, result)
}

// GetPaymentIntent handles getting a payment intent
func (h *HTTPHandler) GetPaymentIntent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "payment intent ID is required")
		return
	}

	intent, err := h.svc.GetPaymentIntent(r.Context(), id)
	if err != nil || intent == nil {
		h.writeError(w, http.StatusNotFound, "payment intent not found")
		return
	}

	h.writeJSON(w, http.StatusOK, intent)
}

// ConfirmPaymentRequest represents the request body
type ConfirmPaymentRequest struct {
	PaymentMethodID string `json:"payment_method_id"`
}

// ConfirmPayment handles confirming a payment
func (h *HTTPHandler) ConfirmPayment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "payment intent ID is required")
		return
	}

	var req ConfirmPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.svc.ConfirmPayment(r.Context(), &service.ConfirmPaymentInput{
		PaymentIntentID: id,
		PaymentMethodID: req.PaymentMethodID,
	})
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// CapturePaymentRequest represents the request body
type CapturePaymentRequest struct {
	Amount *string `json:"amount"`
}

// CapturePayment handles capturing a payment
func (h *HTTPHandler) CapturePayment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "payment intent ID is required")
		return
	}

	var req CapturePaymentRequest
	json.NewDecoder(r.Body).Decode(&req)

	input := &service.CapturePaymentInput{
		PaymentIntentID: id,
	}

	if req.Amount != nil {
		amount, err := decimal.NewFromString(*req.Amount)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid amount format")
			return
		}
		input.Amount = &amount
	}

	payment, err := h.svc.CapturePayment(r.Context(), input)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, payment)
}

// CancelPaymentIntent handles cancelling a payment intent
func (h *HTTPHandler) CancelPaymentIntent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "payment intent ID is required")
		return
	}

	err := h.svc.CancelPaymentIntent(r.Context(), id)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]bool{"cancelled": true})
}

// GetPayment handles getting a payment
func (h *HTTPHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "payment ID is required")
		return
	}

	payment, err := h.svc.GetPayment(r.Context(), id)
	if err != nil || payment == nil {
		h.writeError(w, http.StatusNotFound, "payment not found")
		return
	}

	h.writeJSON(w, http.StatusOK, payment)
}

// ListPayments handles listing payments
func (h *HTTPHandler) ListPayments(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(query.Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	filter := &repository.PaymentFilter{
		OrderID:    query.Get("order_id"),
		CustomerID: query.Get("customer_id"),
		Status:     query.Get("status"),
		Page:       page,
		PageSize:   pageSize,
	}

	payments, total, err := h.svc.ListPayments(r.Context(), filter)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"payments":  payments,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// RefundPaymentRequest represents the request body
type RefundPaymentRequest struct {
	Amount *string `json:"amount"`
	Reason string  `json:"reason"`
}

// RefundPayment handles refunding a payment
func (h *HTTPHandler) RefundPayment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "payment ID is required")
		return
	}

	var req RefundPaymentRequest
	json.NewDecoder(r.Body).Decode(&req)

	input := &service.RefundPaymentInput{
		PaymentID: id,
		Reason:    req.Reason,
	}

	if req.Amount != nil {
		amount, err := decimal.NewFromString(*req.Amount)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "invalid amount format")
			return
		}
		input.Amount = &amount
	}

	refund, err := h.svc.RefundPayment(r.Context(), input)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, refund)
}

// HandleStripeWebhook handles Stripe webhooks
func (h *HTTPHandler) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	// Read body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("Failed to read webhook body", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Get signature header
	signature := r.Header.Get("Stripe-Signature")
	if signature == "" {
		h.logger.Warn("Missing Stripe signature")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Process webhook
	if err := h.svc.ProcessWebhook(r.Context(), body, signature); err != nil {
		h.logger.Error("Failed to process webhook", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// HealthCheck handles health check requests
func (h *HTTPHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

// ReadinessCheck handles readiness check requests
func (h *HTTPHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

