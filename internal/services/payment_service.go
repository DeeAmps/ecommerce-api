// Package services - Payment Service
//
// Chapter 9: Payment Integration
// ==============================
// Stripe payment processing with webhooks

package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
	"github.com/stripe/stripe-go/v76/refund"

	"github.com/yourusername/go-ecommerce/internal/config"
	"github.com/yourusername/go-ecommerce/internal/models"
)

// Payment-related errors
var (
	ErrPaymentFailed      = errors.New("payment failed")
	ErrPaymentNotFound    = errors.New("payment not found")
	ErrRefundFailed       = errors.New("refund failed")
	ErrInvalidAmount      = errors.New("invalid payment amount")
	ErrAlreadyRefunded    = errors.New("payment already refunded")
)

// PaymentService handles payment processing
type PaymentService struct {
	orderService *OrderService
	config       *config.StripeConfig
}

// NewPaymentService creates a new PaymentService
func NewPaymentService(orderService *OrderService, cfg *config.StripeConfig) *PaymentService {
	// Set Stripe API key
	stripe.Key = cfg.SecretKey
	
	return &PaymentService{
		orderService: orderService,
		config:       cfg,
	}
}

// PaymentIntent represents a Stripe payment intent
type PaymentIntent struct {
	ID           string `json:"id"`
	ClientSecret string `json:"client_secret"`
	Amount       int64  `json:"amount"`
	Currency     string `json:"currency"`
	Status       string `json:"status"`
}

// CreatePaymentIntent creates a Stripe payment intent for an order
func (s *PaymentService) CreatePaymentIntent(ctx context.Context, orderID uuid.UUID) (*PaymentIntent, error) {
	// Get order
	order, err := s.orderService.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	// Validate order can be paid
	if order.PaymentStatus != models.PaymentStatusPending {
		return nil, ErrOrderAlreadyPaid
	}

	// Convert total to cents (Stripe uses smallest currency unit)
	amountCents := order.Total.Mul(decimal.NewFromInt(100)).IntPart()

	if amountCents <= 0 {
		return nil, ErrInvalidAmount
	}

	// Create Stripe payment intent
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amountCents),
		Currency: stripe.String(order.Currency),
		Metadata: map[string]string{
			"order_id":     orderID.String(),
			"order_number": order.OrderNumber,
		},
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	}

	// Add idempotency key to prevent duplicate charges
	params.SetIdempotencyKey(fmt.Sprintf("order_%s", orderID.String()))

	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment intent: %w", err)
	}

	// Store payment intent ID on order
	if err := s.orderService.SetPaymentIntent(ctx, orderID, pi.ID); err != nil {
		return nil, fmt.Errorf("failed to save payment intent: %w", err)
	}

	return &PaymentIntent{
		ID:           pi.ID,
		ClientSecret: pi.ClientSecret,
		Amount:       pi.Amount,
		Currency:     string(pi.Currency),
		Status:       string(pi.Status),
	}, nil
}

// GetPaymentIntent retrieves a payment intent by ID
func (s *PaymentService) GetPaymentIntent(ctx context.Context, paymentIntentID string) (*PaymentIntent, error) {
	pi, err := paymentintent.Get(paymentIntentID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment intent: %w", err)
	}

	return &PaymentIntent{
		ID:           pi.ID,
		ClientSecret: pi.ClientSecret,
		Amount:       pi.Amount,
		Currency:     string(pi.Currency),
		Status:       string(pi.Status),
	}, nil
}

// ConfirmPayment manually confirms a payment (for server-side confirmation)
func (s *PaymentService) ConfirmPayment(ctx context.Context, paymentIntentID string) (*PaymentIntent, error) {
	params := &stripe.PaymentIntentConfirmParams{}
	
	pi, err := paymentintent.Confirm(paymentIntentID, params)
	if err != nil {
		return nil, fmt.Errorf("failed to confirm payment: %w", err)
	}

	return &PaymentIntent{
		ID:           pi.ID,
		ClientSecret: pi.ClientSecret,
		Amount:       pi.Amount,
		Currency:     string(pi.Currency),
		Status:       string(pi.Status),
	}, nil
}

// CancelPaymentIntent cancels a payment intent
func (s *PaymentService) CancelPaymentIntent(ctx context.Context, paymentIntentID string) error {
	_, err := paymentintent.Cancel(paymentIntentID, nil)
	if err != nil {
		return fmt.Errorf("failed to cancel payment intent: %w", err)
	}
	return nil
}

// HandlePaymentSuccess handles successful payment (called from webhook)
func (s *PaymentService) HandlePaymentSuccess(ctx context.Context, paymentIntentID string) error {
	// Get order by payment intent
	order, err := s.orderService.GetByPaymentIntentID(ctx, paymentIntentID)
	if err != nil {
		return fmt.Errorf("failed to get order: %w", err)
	}

	// Mark order as paid
	if err := s.orderService.MarkAsPaid(ctx, order.ID, models.PaymentMethodStripe); err != nil {
		return fmt.Errorf("failed to mark order as paid: %w", err)
	}

	// TODO: Send order confirmation email (Chapter 25)
	// TODO: Publish order.paid event (Chapter 18)

	return nil
}

// HandlePaymentFailure handles failed payment (called from webhook)
func (s *PaymentService) HandlePaymentFailure(ctx context.Context, paymentIntentID string, failureMessage string) error {
	// Get order by payment intent
	order, err := s.orderService.GetByPaymentIntentID(ctx, paymentIntentID)
	if err != nil {
		return fmt.Errorf("failed to get order: %w", err)
	}

	// Update payment status to failed
	// Note: We don't cancel the order automatically - user can retry
	note := fmt.Sprintf("Payment failed: %s", failureMessage)
	req := &models.UpdateOrderStatusRequest{
		Status: string(models.OrderStatusPending),
		Notes:  &note,
	}
	
	_, err = s.orderService.UpdateStatus(ctx, order.ID, req, nil)
	if err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}

	return nil
}

// RefundPayment creates a refund for a payment
func (s *PaymentService) RefundPayment(ctx context.Context, orderID uuid.UUID, amount *decimal.Decimal, reason string) (*RefundResult, error) {
	// Get order
	order, err := s.orderService.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	// Validate order can be refunded
	if !order.IsRefundable() {
		return nil, ErrRefundFailed
	}

	if order.PaymentIntentID == nil {
		return nil, ErrPaymentNotFound
	}

	// Calculate refund amount
	var refundAmount int64
	if amount != nil {
		refundAmount = amount.Mul(decimal.NewFromInt(100)).IntPart()
	} else {
		refundAmount = order.Total.Mul(decimal.NewFromInt(100)).IntPart()
	}

	// Create refund
	params := &stripe.RefundParams{
		PaymentIntent: stripe.String(*order.PaymentIntentID),
		Amount:        stripe.Int64(refundAmount),
		Reason:        stripe.String(mapRefundReason(reason)),
		Metadata: map[string]string{
			"order_id": orderID.String(),
			"reason":   reason,
		},
	}

	r, err := refund.New(params)
	if err != nil {
		return nil, fmt.Errorf("failed to create refund: %w", err)
	}

	// Update order status
	isFullRefund := decimal.NewFromInt(refundAmount).Equal(order.Total.Mul(decimal.NewFromInt(100)))
	
	if isFullRefund {
		// Full refund - cancel the order
		s.orderService.CancelOrder(ctx, orderID, "Fully refunded: "+reason)
	}

	return &RefundResult{
		ID:       r.ID,
		Amount:   r.Amount,
		Currency: string(r.Currency),
		Status:   string(r.Status),
	}, nil
}

// RefundResult represents a refund result
type RefundResult struct {
	ID       string `json:"id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

// mapRefundReason maps our reason to Stripe reason
func mapRefundReason(reason string) string {
	switch reason {
	case "duplicate":
		return string(stripe.RefundReasonDuplicate)
	case "fraudulent":
		return string(stripe.RefundReasonFraudulent)
	default:
		return string(stripe.RefundReasonRequestedByCustomer)
	}
}

// GetPaymentMethods retrieves saved payment methods for a customer
// Note: Full implementation requires stripe/paymentmethod package
func (s *PaymentService) GetPaymentMethods(ctx context.Context, stripeCustomerID string) ([]*PaymentMethod, error) {
	// This is a placeholder - full implementation would use:
	// params := &stripe.PaymentMethodListParams{
	//     Customer: stripe.String(stripeCustomerID),
	//     Type:     stripe.String("card"),
	// }
	// iter := paymentmethod.List(params)
	
	// For now, return empty list
	return []*PaymentMethod{}, nil
}

// PaymentMethod represents a saved payment method
type PaymentMethod struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Card     *Card  `json:"card,omitempty"`
	IsDefault bool  `json:"is_default"`
}

// Card represents card details
type Card struct {
	Brand    string `json:"brand"`
	Last4    string `json:"last4"`
	ExpMonth int64  `json:"exp_month"`
	ExpYear  int64  `json:"exp_year"`
}

// CalculateFees calculates payment processing fees
func (s *PaymentService) CalculateFees(amount decimal.Decimal) decimal.Decimal {
	// Stripe fee: 2.9% + $0.30
	percentage := decimal.NewFromFloat(0.029)
	flatFee := decimal.NewFromFloat(0.30)
	
	fee := amount.Mul(percentage).Add(flatFee).Round(2)
	return fee
}

