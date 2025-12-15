// Package provider provides payment provider integrations
//
// Chapter 24: Payment Service
// ============================
// Payment provider abstraction for Stripe, PayPal, etc.

package provider

import (
	"context"

	"github.com/shopspring/decimal"
)

// PaymentProvider defines the interface for payment providers
type PaymentProvider interface {
	// CreatePaymentIntent creates a payment intent
	CreatePaymentIntent(ctx context.Context, input *CreateIntentInput) (*CreateIntentResult, error)

	// ConfirmPayment confirms a payment
	ConfirmPayment(ctx context.Context, input *ConfirmPaymentInput) (*ConfirmPaymentResult, error)

	// CapturePayment captures an authorized payment
	CapturePayment(ctx context.Context, input *CapturePaymentInput) (*CapturePaymentResult, error)

	// RefundPayment refunds a payment
	RefundPayment(ctx context.Context, input *RefundPaymentInput) (*RefundPaymentResult, error)

	// CancelPaymentIntent cancels a payment intent
	CancelPaymentIntent(ctx context.Context, providerIntentID string) error

	// ParseWebhook parses and validates a webhook payload
	ParseWebhook(payload []byte, signature string) (*WebhookEvent, error)
}

// CreateIntentInput represents input for creating a payment intent
type CreateIntentInput struct {
	Amount   decimal.Decimal
	Currency string
	Metadata map[string]string
}

// CreateIntentResult represents the result of creating a payment intent
type CreateIntentResult struct {
	ProviderID   string
	ClientSecret string
	Status       string
}

// ConfirmPaymentInput represents input for confirming a payment
type ConfirmPaymentInput struct {
	ProviderIntentID string
	PaymentMethodID  string
}

// ConfirmPaymentResult represents the result of confirming a payment
type ConfirmPaymentResult struct {
	ProviderPaymentID string
	Status            string
	RequiresAction    bool
	ActionURL         string
	Last4             string
	CardBrand         string
}

// CapturePaymentInput represents input for capturing a payment
type CapturePaymentInput struct {
	ProviderIntentID string
	Amount           decimal.Decimal
}

// CapturePaymentResult represents the result of capturing a payment
type CapturePaymentResult struct {
	ProviderPaymentID string
	Status            string
}

// RefundPaymentInput represents input for refunding a payment
type RefundPaymentInput struct {
	ProviderPaymentID string
	Amount            decimal.Decimal
}

// RefundPaymentResult represents the result of refunding a payment
type RefundPaymentResult struct {
	ProviderRefundID string
	Status           string
}

// WebhookEvent represents a parsed webhook event
type WebhookEvent struct {
	Type             string
	ProviderIntentID string
	Data             map[string]interface{}
}

