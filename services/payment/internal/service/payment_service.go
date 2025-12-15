// Package service provides business logic for the Payment Service
//
// Chapter 24: Payment Service
// ============================
// Payment service with PCI compliance considerations

package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shopspring/decimal"
	"github.com/yourusername/go-ecommerce/services/payment/internal/provider"
	"github.com/yourusername/go-ecommerce/services/payment/internal/repository"
)

// PaymentService provides payment business logic
type PaymentService struct {
	repo           repository.PaymentRepository
	stripeProvider provider.PaymentProvider
	logger         *slog.Logger
}

// NewPaymentService creates a new payment service
func NewPaymentService(
	repo repository.PaymentRepository,
	stripeProvider provider.PaymentProvider,
	logger *slog.Logger,
) *PaymentService {
	return &PaymentService{
		repo:           repo,
		stripeProvider: stripeProvider,
		logger:         logger,
	}
}

// CreatePaymentIntentInput represents input for creating a payment intent
type CreatePaymentIntentInput struct {
	OrderID       string
	CustomerID    string
	Amount        decimal.Decimal
	Currency      string
	PaymentMethod string
	IdempotencyKey string
	Metadata      map[string]string
}

// CreatePaymentIntentResult represents the result of creating a payment intent
type CreatePaymentIntentResult struct {
	PaymentIntentID string
	ClientSecret    string
	Status          string
}

// CreatePaymentIntent creates a new payment intent
func (s *PaymentService) CreatePaymentIntent(ctx context.Context, input *CreatePaymentIntentInput) (*CreatePaymentIntentResult, error) {
	s.logger.Info("Creating payment intent",
		"order_id", input.OrderID,
		"amount", input.Amount.String(),
		"currency", input.Currency,
	)

	// Check idempotency
	if input.IdempotencyKey != "" {
		existing, _ := s.repo.GetIdempotencyKey(ctx, input.IdempotencyKey)
		if existing != "" {
			// Return existing result
			intent, _ := s.repo.GetPaymentIntent(ctx, existing)
			if intent != nil {
				return &CreatePaymentIntentResult{
					PaymentIntentID: intent.ID,
					ClientSecret:    intent.ClientSecret,
					Status:          intent.Status,
				}, nil
			}
		}
	}

	// Validate input
	if err := s.validateCreateIntentInput(input); err != nil {
		return nil, err
	}

	// Create intent with payment provider (e.g., Stripe)
	providerResult, err := s.stripeProvider.CreatePaymentIntent(ctx, &provider.CreateIntentInput{
		Amount:   input.Amount,
		Currency: input.Currency,
		Metadata: input.Metadata,
	})
	if err != nil {
		s.logger.Error("Failed to create payment intent with provider", "error", err)
		return nil, fmt.Errorf("failed to create payment intent: %w", err)
	}

	// Save to database
	intent := &repository.PaymentIntent{
		OrderID:          input.OrderID,
		CustomerID:       input.CustomerID,
		Amount:           input.Amount,
		Currency:         input.Currency,
		Status:           repository.PaymentIntentStatusRequiresPayment,
		PaymentMethod:    input.PaymentMethod,
		Provider:         "stripe",
		ProviderIntentID: providerResult.ProviderID,
		ClientSecret:     providerResult.ClientSecret,
	}

	if err := s.repo.CreatePaymentIntent(ctx, intent); err != nil {
		s.logger.Error("Failed to save payment intent", "error", err)
		return nil, fmt.Errorf("failed to save payment intent: %w", err)
	}

	// Store idempotency key
	if input.IdempotencyKey != "" {
		s.repo.SetIdempotencyKey(ctx, input.IdempotencyKey, intent.ID, 24*time.Hour)
	}

	s.logger.Info("Payment intent created",
		"intent_id", intent.ID,
		"provider_id", intent.ProviderIntentID,
	)

	return &CreatePaymentIntentResult{
		PaymentIntentID: intent.ID,
		ClientSecret:    intent.ClientSecret,
		Status:          intent.Status,
	}, nil
}

// ConfirmPaymentInput represents input for confirming a payment
type ConfirmPaymentInput struct {
	PaymentIntentID string
	PaymentMethodID string
}

// ConfirmPaymentResult represents the result of confirming a payment
type ConfirmPaymentResult struct {
	Payment        *repository.Payment
	RequiresAction bool
	ActionURL      string
}

// ConfirmPayment confirms a payment intent
func (s *PaymentService) ConfirmPayment(ctx context.Context, input *ConfirmPaymentInput) (*ConfirmPaymentResult, error) {
	intent, err := s.repo.GetPaymentIntent(ctx, input.PaymentIntentID)
	if err != nil || intent == nil {
		return nil, fmt.Errorf("payment intent not found")
	}

	// Confirm with provider
	result, err := s.stripeProvider.ConfirmPayment(ctx, &provider.ConfirmPaymentInput{
		ProviderIntentID: intent.ProviderIntentID,
		PaymentMethodID:  input.PaymentMethodID,
	})
	if err != nil {
		s.logger.Error("Failed to confirm payment", "error", err)
		return nil, fmt.Errorf("failed to confirm payment: %w", err)
	}

	// Check if 3D Secure or other action is required
	if result.RequiresAction {
		intent.Status = repository.PaymentIntentStatusRequiresAction
		s.repo.UpdatePaymentIntent(ctx, intent)

		return &ConfirmPaymentResult{
			RequiresAction: true,
			ActionURL:      result.ActionURL,
		}, nil
	}

	// Payment succeeded
	intent.Status = repository.PaymentIntentStatusSucceeded
	s.repo.UpdatePaymentIntent(ctx, intent)

	// Create payment record
	payment := &repository.Payment{
		PaymentIntentID:   intent.ID,
		OrderID:           intent.OrderID,
		CustomerID:        intent.CustomerID,
		Amount:            intent.Amount,
		Currency:          intent.Currency,
		Status:            repository.PaymentStatusSucceeded,
		PaymentMethod:     intent.PaymentMethod,
		Provider:          intent.Provider,
		ProviderPaymentID: result.ProviderPaymentID,
		Last4:             result.Last4,
		CardBrand:         result.CardBrand,
		ProcessedAt:       time.Now(),
	}

	if err := s.repo.CreatePayment(ctx, payment); err != nil {
		s.logger.Error("Failed to create payment record", "error", err)
	}

	s.logger.Info("Payment confirmed", "payment_id", payment.ID, "order_id", payment.OrderID)

	return &ConfirmPaymentResult{
		Payment: payment,
	}, nil
}

// CapturePaymentInput represents input for capturing a payment
type CapturePaymentInput struct {
	PaymentIntentID string
	Amount          *decimal.Decimal // Optional: for partial capture
}

// CapturePayment captures an authorized payment
func (s *PaymentService) CapturePayment(ctx context.Context, input *CapturePaymentInput) (*repository.Payment, error) {
	intent, err := s.repo.GetPaymentIntent(ctx, input.PaymentIntentID)
	if err != nil || intent == nil {
		return nil, fmt.Errorf("payment intent not found")
	}

	amount := intent.Amount
	if input.Amount != nil {
		amount = *input.Amount
	}

	// Capture with provider
	result, err := s.stripeProvider.CapturePayment(ctx, &provider.CapturePaymentInput{
		ProviderIntentID: intent.ProviderIntentID,
		Amount:           amount,
	})
	if err != nil {
		s.logger.Error("Failed to capture payment", "error", err)
		return nil, fmt.Errorf("failed to capture payment: %w", err)
	}

	// Update intent status
	intent.Status = repository.PaymentIntentStatusSucceeded
	s.repo.UpdatePaymentIntent(ctx, intent)

	// Create payment record
	payment := &repository.Payment{
		PaymentIntentID:   intent.ID,
		OrderID:           intent.OrderID,
		CustomerID:        intent.CustomerID,
		Amount:            amount,
		Currency:          intent.Currency,
		Status:            repository.PaymentStatusSucceeded,
		PaymentMethod:     intent.PaymentMethod,
		Provider:          intent.Provider,
		ProviderPaymentID: result.ProviderPaymentID,
		ProcessedAt:       time.Now(),
	}

	if err := s.repo.CreatePayment(ctx, payment); err != nil {
		s.logger.Error("Failed to create payment record", "error", err)
		return nil, err
	}

	s.logger.Info("Payment captured", "payment_id", payment.ID)

	return payment, nil
}

// RefundPaymentInput represents input for refunding a payment
type RefundPaymentInput struct {
	PaymentID string
	Amount    *decimal.Decimal // Optional: for partial refund
	Reason    string
}

// RefundPayment refunds a payment
func (s *PaymentService) RefundPayment(ctx context.Context, input *RefundPaymentInput) (*repository.Refund, error) {
	payment, err := s.repo.GetPayment(ctx, input.PaymentID)
	if err != nil || payment == nil {
		return nil, fmt.Errorf("payment not found")
	}

	if payment.Status != repository.PaymentStatusSucceeded {
		return nil, fmt.Errorf("payment cannot be refunded in status: %s", payment.Status)
	}

	amount := payment.Amount
	if input.Amount != nil {
		amount = *input.Amount
	}

	// Check refund amount doesn't exceed payment
	existingRefunds, _ := s.repo.ListRefunds(ctx, payment.ID)
	totalRefunded := decimal.Zero
	for _, r := range existingRefunds {
		if r.Status == repository.RefundStatusSucceeded {
			totalRefunded = totalRefunded.Add(r.Amount)
		}
	}

	if totalRefunded.Add(amount).GreaterThan(payment.Amount) {
		return nil, fmt.Errorf("refund amount exceeds available amount")
	}

	// Process refund with provider
	result, err := s.stripeProvider.RefundPayment(ctx, &provider.RefundPaymentInput{
		ProviderPaymentID: payment.ProviderPaymentID,
		Amount:            amount,
	})
	if err != nil {
		s.logger.Error("Failed to process refund", "error", err)
		return nil, fmt.Errorf("failed to process refund: %w", err)
	}

	// Create refund record
	now := time.Now()
	refund := &repository.Refund{
		PaymentID:        payment.ID,
		Amount:           amount,
		Currency:         payment.Currency,
		Status:           repository.RefundStatusSucceeded,
		Reason:           input.Reason,
		Provider:         payment.Provider,
		ProviderRefundID: result.ProviderRefundID,
		ProcessedAt:      &now,
	}

	if err := s.repo.CreateRefund(ctx, refund); err != nil {
		s.logger.Error("Failed to create refund record", "error", err)
		return nil, err
	}

	s.logger.Info("Payment refunded", "refund_id", refund.ID, "payment_id", payment.ID)

	return refund, nil
}

// CancelPaymentIntent cancels a payment intent
func (s *PaymentService) CancelPaymentIntent(ctx context.Context, paymentIntentID string) error {
	intent, err := s.repo.GetPaymentIntent(ctx, paymentIntentID)
	if err != nil || intent == nil {
		return fmt.Errorf("payment intent not found")
	}

	if intent.Status == repository.PaymentIntentStatusSucceeded {
		return fmt.Errorf("cannot cancel a succeeded payment intent")
	}

	// Cancel with provider
	if err := s.stripeProvider.CancelPaymentIntent(ctx, intent.ProviderIntentID); err != nil {
		s.logger.Error("Failed to cancel payment intent", "error", err)
		return fmt.Errorf("failed to cancel payment intent: %w", err)
	}

	// Update status
	intent.Status = repository.PaymentIntentStatusCanceled
	s.repo.UpdatePaymentIntent(ctx, intent)

	s.logger.Info("Payment intent cancelled", "intent_id", paymentIntentID)

	return nil
}

// GetPaymentIntent retrieves a payment intent
func (s *PaymentService) GetPaymentIntent(ctx context.Context, id string) (*repository.PaymentIntent, error) {
	return s.repo.GetPaymentIntent(ctx, id)
}

// GetPayment retrieves a payment
func (s *PaymentService) GetPayment(ctx context.Context, id string) (*repository.Payment, error) {
	return s.repo.GetPayment(ctx, id)
}

// ListPayments lists payments
func (s *PaymentService) ListPayments(ctx context.Context, filter *repository.PaymentFilter) ([]*repository.Payment, int, error) {
	return s.repo.ListPayments(ctx, filter)
}

// ProcessWebhook processes payment provider webhooks
func (s *PaymentService) ProcessWebhook(ctx context.Context, payload []byte, signature string) error {
	// Verify and parse webhook
	event, err := s.stripeProvider.ParseWebhook(payload, signature)
	if err != nil {
		return fmt.Errorf("failed to parse webhook: %w", err)
	}

	s.logger.Info("Processing webhook", "event_type", event.Type)

	switch event.Type {
	case "payment_intent.succeeded":
		return s.handlePaymentSucceeded(ctx, event)
	case "payment_intent.payment_failed":
		return s.handlePaymentFailed(ctx, event)
	case "charge.refunded":
		return s.handleRefund(ctx, event)
	}

	return nil
}

func (s *PaymentService) handlePaymentSucceeded(ctx context.Context, event *provider.WebhookEvent) error {
	intent, err := s.repo.GetPaymentIntentByProviderID(ctx, event.ProviderIntentID)
	if err != nil || intent == nil {
		return fmt.Errorf("payment intent not found")
	}

	intent.Status = repository.PaymentIntentStatusSucceeded
	return s.repo.UpdatePaymentIntent(ctx, intent)
}

func (s *PaymentService) handlePaymentFailed(ctx context.Context, event *provider.WebhookEvent) error {
	intent, err := s.repo.GetPaymentIntentByProviderID(ctx, event.ProviderIntentID)
	if err != nil || intent == nil {
		return fmt.Errorf("payment intent not found")
	}

	intent.Status = repository.PaymentIntentStatusRequiresPayment
	return s.repo.UpdatePaymentIntent(ctx, intent)
}

func (s *PaymentService) handleRefund(ctx context.Context, event *provider.WebhookEvent) error {
	// Handle refund webhook
	s.logger.Info("Refund webhook received", "provider_id", event.ProviderIntentID)
	return nil
}

func (s *PaymentService) validateCreateIntentInput(input *CreatePaymentIntentInput) error {
	if input.OrderID == "" {
		return fmt.Errorf("order ID is required")
	}
	if input.Amount.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("amount must be greater than zero")
	}
	if input.Currency == "" {
		return fmt.Errorf("currency is required")
	}
	return nil
}

