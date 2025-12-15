# Chapter 24: Payment Service

## Learning Objectives

By the end of this chapter, you will:
- Build a Payment microservice with PCI compliance in mind
- Implement payment intents for secure payment flows
- Handle webhooks from payment providers
- Process refunds safely
- Understand idempotency in payment processing

## Introduction

The Payment Service handles all financial transactions. It must be designed with security and PCI DSS compliance as top priorities.

## PCI DSS Compliance Principles

### Never Store Sensitive Card Data

```go
// Payment record - only stores non-sensitive data
type Payment struct {
    ID                string
    PaymentIntentID   string
    Amount            decimal.Decimal
    // PCI Compliance: Only store last 4 digits
    Last4             string  // "4242" not "4242424242424242"
    CardBrand         string  // "visa"
    // Never store: CVV, full card number, PIN
}
```

### Use Payment Provider Tokens

```go
// Use Stripe's client-side tokenization
// Card details go directly to Stripe, never touch our servers
//
// Frontend (React example):
// const { error, paymentMethod } = await stripe.createPaymentMethod({
//     type: 'card',
//     card: elements.getElement(CardElement),
// });
```

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     Payment Service                              │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐      │
│  │  HTTP/gRPC   │    │   Webhook    │    │  Provider    │      │
│  │   Handler    │    │   Handler    │    │  Adapter     │      │
│  └──────┬───────┘    └──────┬───────┘    └──────┬───────┘      │
│         │                   │                   │               │
│         └──────────┬────────┴───────────────────┘               │
│                    │                                            │
│         ┌──────────▼───────────┐                               │
│         │   Payment Service    │                               │
│         └──────────┬───────────┘                               │
│                    │                                            │
│         ┌──────────▼───────────┐                               │
│         │     Repository       │                               │
│         └──────────┬───────────┘                               │
└────────────────────┼────────────────────────────────────────────┘
                     │
          ┌──────────┼──────────┐
          ▼          ▼          ▼
     PostgreSQL    Redis      Stripe
     (payments)  (idempotency)  API
```

## Payment Intent Flow

```
1. Client requests payment intent
   │
   ▼
2. Create PaymentIntent with provider
   │
   ▼
3. Return client_secret to frontend
   │
   ▼
4. Frontend confirms payment with Stripe.js
   │
   ▼
5. Webhook confirms payment success
   │
   ▼
6. Update order status
```

## Repository Layer

```go
type PaymentIntent struct {
    ID               string
    OrderID          string
    CustomerID       string
    Amount           decimal.Decimal
    Currency         string
    Status           string          // requires_payment_method, succeeded, etc.
    Provider         string          // stripe, paypal
    ProviderIntentID string          // pi_xxx
    ClientSecret     string          // For frontend
    CreatedAt        time.Time
}

type PaymentRepository interface {
    CreatePaymentIntent(ctx context.Context, intent *PaymentIntent) error
    GetPaymentIntent(ctx context.Context, id string) (*PaymentIntent, error)
    UpdatePaymentIntent(ctx context.Context, intent *PaymentIntent) error
    CreatePayment(ctx context.Context, payment *Payment) error
    GetPayment(ctx context.Context, id string) (*Payment, error)
    CreateRefund(ctx context.Context, refund *Refund) error
    // Idempotency
    GetIdempotencyKey(ctx context.Context, key string) (string, error)
    SetIdempotencyKey(ctx context.Context, key, value string, ttl time.Duration) error
}
```

## Payment Provider Abstraction

```go
type PaymentProvider interface {
    CreatePaymentIntent(ctx context.Context, input *CreateIntentInput) (*CreateIntentResult, error)
    ConfirmPayment(ctx context.Context, input *ConfirmPaymentInput) (*ConfirmPaymentResult, error)
    CapturePayment(ctx context.Context, input *CapturePaymentInput) (*CapturePaymentResult, error)
    RefundPayment(ctx context.Context, input *RefundPaymentInput) (*RefundPaymentResult, error)
    CancelPaymentIntent(ctx context.Context, providerIntentID string) error
    ParseWebhook(payload []byte, signature string) (*WebhookEvent, error)
}
```

## Idempotency

Payment operations must be idempotent to prevent duplicate charges:

```go
func (s *PaymentService) CreatePaymentIntent(ctx context.Context, input *CreatePaymentIntentInput) (*CreatePaymentIntentResult, error) {
    // Check idempotency key
    if input.IdempotencyKey != "" {
        existing, _ := s.repo.GetIdempotencyKey(ctx, input.IdempotencyKey)
        if existing != "" {
            // Return cached result instead of creating new intent
            intent, _ := s.repo.GetPaymentIntent(ctx, existing)
            if intent != nil {
                return &CreatePaymentIntentResult{
                    PaymentIntentID: intent.ID,
                    ClientSecret:    intent.ClientSecret,
                }, nil
            }
        }
    }

    // Create new payment intent
    result, err := s.createPaymentIntent(ctx, input)
    if err != nil {
        return nil, err
    }

    // Store idempotency key
    if input.IdempotencyKey != "" {
        s.repo.SetIdempotencyKey(ctx, input.IdempotencyKey, result.PaymentIntentID, 24*time.Hour)
    }

    return result, nil
}
```

## Webhook Handling

```go
func (h *HTTPHandler) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
    // Read body
    body, err := io.ReadAll(r.Body)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    // Verify signature - CRITICAL for security
    signature := r.Header.Get("Stripe-Signature")
    if signature == "" {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    // Process webhook
    if err := h.svc.ProcessWebhook(r.Context(), body, signature); err != nil {
        w.WriteHeader(http.StatusBadRequest)
        return
    }

    w.WriteHeader(http.StatusOK)
}
```

## Security Headers

```go
func securityHeaders(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Prevent caching of sensitive data
        w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
        
        // Security headers
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("Strict-Transport-Security", "max-age=31536000")
        
        next.ServeHTTP(w, r)
    })
}
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/payments/intents | Create payment intent |
| GET | /api/v1/payments/intents/{id} | Get payment intent |
| POST | /api/v1/payments/intents/{id}/confirm | Confirm payment |
| POST | /api/v1/payments/intents/{id}/capture | Capture authorized payment |
| POST | /api/v1/payments/intents/{id}/cancel | Cancel payment intent |
| GET | /api/v1/payments/{id} | Get payment |
| GET | /api/v1/payments | List payments |
| POST | /api/v1/payments/{id}/refund | Refund a payment |
| POST | /webhooks/stripe | Handle Stripe webhooks |

## Testing

```bash
# Create payment intent
curl -X POST http://localhost:8083/api/v1/payments/intents \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: unique-key-123" \
  -d '{
    "order_id": "order-123",
    "customer_id": "cust-456",
    "amount": "99.99",
    "currency": "usd"
  }'

# Confirm payment (normally done via frontend)
curl -X POST http://localhost:8083/api/v1/payments/intents/{id}/confirm \
  -H "Content-Type: application/json" \
  -d '{"payment_method_id": "pm_xxx"}'

# Refund payment
curl -X POST http://localhost:8083/api/v1/payments/{id}/refund \
  -H "Content-Type: application/json" \
  -d '{"amount": "50.00", "reason": "customer request"}'
```

## Best Practices

1. **Never log sensitive data**: Card numbers, CVV, full tokens
2. **Always use HTTPS**: Encrypt all traffic
3. **Validate webhooks**: Check signatures before processing
4. **Use idempotency keys**: Prevent duplicate charges
5. **Implement retry logic**: Payment providers can have temporary failures
6. **Store minimal data**: Only what's needed for reconciliation
7. **Audit logging**: Log all payment operations (without sensitive data)

## Exercises

1. **Add PayPal support**: Implement the PaymentProvider interface for PayPal
2. **Implement retry logic**: Add exponential backoff for provider calls
3. **Add audit logging**: Log all payment operations securely
4. **Implement 3D Secure**: Handle authentication flows

## Summary

In this chapter, we built a Payment Service that:
- Uses payment intents for secure payment flows
- Abstracts payment providers for flexibility
- Implements idempotency to prevent duplicate charges
- Handles webhooks securely
- Follows PCI DSS principles

## Next Steps

In Chapter 25, we'll build the Notification Service for sending emails, SMS, and push notifications.

