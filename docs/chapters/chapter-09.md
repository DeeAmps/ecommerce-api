# Chapter 9: Payment Integration

> **Branch:** `chapter-09-payment-integration`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Integrate Stripe for payment processing
- Handle payment webhooks securely
- Implement idempotent payment operations
- Process refunds
- Understand PCI compliance basics

---

## 📚 Prerequisites

- Completed Chapters 1-8
- Stripe account (test mode)
- Understanding of webhooks

---

## 💳 Payment Integration Overview

### Stripe Payment Flow

```
┌─────────────────────────────────────────────────────────────┐
│                    Your Backend                              │
│                                                              │
│  1. Create Order ────────────────────────────────────────┐  │
│                                                           │  │
│  2. Create Payment Intent ─────────────────────────────┐ │  │
│     POST /v1/payment_intents                           │ │  │
│     { amount, currency, metadata }                     │ │  │
│                                                        │ │  │
│  ◄────── client_secret ───────────────────────────────┘ │  │
│                                                          │  │
└──────────────────────────────────────────────────────────┼──┘
                                                           │
                                                           ▼
┌─────────────────────────────────────────────────────────────┐
│                     Frontend                                 │
│                                                              │
│  3. Collect Payment Details (Stripe Elements)               │
│                                                              │
│  4. Confirm Payment Intent                                   │
│     stripe.confirmCardPayment(clientSecret, {...})          │
│                                                              │
└─────────────────────────────────────────────────────────────┘
                                                           │
                                                           ▼
┌─────────────────────────────────────────────────────────────┐
│                       Stripe                                 │
│                                                              │
│  5. Process Payment                                          │
│                                                              │
│  6. Send Webhook ──────────────────────────────────────────┐│
│     payment_intent.succeeded                                ││
│                                                             ││
└─────────────────────────────────────────────────────────────┼┘
                                                              │
                                                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Your Backend                              │
│                                                              │
│  7. Handle Webhook                                           │
│     - Verify signature                                       │
│     - Update order status                                    │
│     - Send confirmation email                                │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 API Endpoints

### Create Payment Intent
```bash
POST /api/v1/payments/create-intent/{orderId}
Authorization: Bearer <token>

# Response
{
    "success": true,
    "data": {
        "id": "pi_xxx",
        "client_secret": "pi_xxx_secret_xxx",
        "amount": 16497,
        "currency": "usd",
        "status": "requires_payment_method"
    }
}
```

### Get Payment Intent
```bash
GET /api/v1/payments/intent/{intentId}
```

### Refund Payment (Admin)
```bash
POST /api/v1/payments/refund/{orderId}
Authorization: Bearer <admin-token>

{
    "amount": "50.00",  // Optional, omit for full refund
    "reason": "Customer returned item"
}
```

### Stripe Webhook
```bash
POST /api/v1/webhooks/stripe
Stripe-Signature: t=xxx,v1=xxx

# Raw event payload from Stripe
```

---

## 🔧 Implementation Details

### Payment Service

```go
// Create payment intent
func (s *PaymentService) CreatePaymentIntent(ctx context.Context, orderID uuid.UUID) (*PaymentIntent, error) {
    order, err := s.orderService.GetByID(ctx, orderID)
    if err != nil {
        return nil, err
    }

    // Convert to cents
    amountCents := order.Total.Mul(decimal.NewFromInt(100)).IntPart()

    params := &stripe.PaymentIntentParams{
        Amount:   stripe.Int64(amountCents),
        Currency: stripe.String(order.Currency),
        Metadata: map[string]string{
            "order_id": orderID.String(),
        },
        AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
            Enabled: stripe.Bool(true),
        },
    }

    // Idempotency key prevents duplicate charges
    params.SetIdempotencyKey(fmt.Sprintf("order_%s", orderID.String()))

    pi, err := paymentintent.New(params)
    if err != nil {
        return nil, err
    }

    // Store payment intent ID
    s.orderService.SetPaymentIntent(ctx, orderID, pi.ID)

    return &PaymentIntent{
        ID:           pi.ID,
        ClientSecret: pi.ClientSecret,
        Amount:       pi.Amount,
        Currency:     string(pi.Currency),
        Status:       string(pi.Status),
    }, nil
}
```

### Webhook Handler

```go
func (h *PaymentHandler) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
    // Read body
    payload, _ := io.ReadAll(r.Body)
    
    // Verify signature (CRITICAL!)
    sigHeader := r.Header.Get("Stripe-Signature")
    event, err := webhook.ConstructEvent(payload, sigHeader, webhookSecret)
    if err != nil {
        http.Error(w, "Invalid signature", 400)
        return
    }

    // Handle event
    switch event.Type {
    case "payment_intent.succeeded":
        var pi stripe.PaymentIntent
        json.Unmarshal(event.Data.Raw, &pi)
        h.paymentService.HandlePaymentSuccess(ctx, pi.ID)
        
    case "payment_intent.payment_failed":
        // Handle failure
        
    case "charge.refunded":
        // Handle refund confirmation
    }

    w.WriteHeader(200)
}
```

### Refund Processing

```go
func (s *PaymentService) RefundPayment(ctx context.Context, orderID uuid.UUID, amount *decimal.Decimal, reason string) (*RefundResult, error) {
    order, err := s.orderService.GetByID(ctx, orderID)
    if err != nil {
        return nil, err
    }

    if !order.IsRefundable() {
        return nil, ErrRefundFailed
    }

    var refundAmount int64
    if amount != nil {
        refundAmount = amount.Mul(decimal.NewFromInt(100)).IntPart()
    } else {
        refundAmount = order.Total.Mul(decimal.NewFromInt(100)).IntPart()
    }

    params := &stripe.RefundParams{
        PaymentIntent: stripe.String(*order.PaymentIntentID),
        Amount:        stripe.Int64(refundAmount),
        Reason:        stripe.String("requested_by_customer"),
    }

    r, err := refund.New(params)
    if err != nil {
        return nil, err
    }

    return &RefundResult{
        ID:     r.ID,
        Amount: r.Amount,
        Status: string(r.Status),
    }, nil
}
```

---

## 🔐 Security Best Practices

### 1. Webhook Signature Verification
```go
// ALWAYS verify webhook signatures
event, err := webhook.ConstructEvent(payload, sigHeader, webhookSecret)
if err != nil {
    return // Don't process unverified events
}
```

### 2. Idempotency Keys
```go
// Prevent duplicate charges
params.SetIdempotencyKey(fmt.Sprintf("order_%s", orderID.String()))
```

### 3. Never Log Sensitive Data
```go
// BAD
log.Printf("Card number: %s", cardNumber)

// GOOD
log.Printf("Payment processed for order: %s", orderID)
```

### 4. Use Test Mode in Development
```go
if config.Environment != "production" {
    stripe.Key = "sk_test_xxx" // Test key
}
```

### 5. PCI Compliance
- Never handle raw card numbers on your server
- Use Stripe Elements or Checkout for card collection
- Store only Stripe payment intent IDs

---

## 🎯 Webhook Events to Handle

| Event | Action |
|-------|--------|
| `payment_intent.succeeded` | Mark order as paid |
| `payment_intent.payment_failed` | Update payment status |
| `charge.refunded` | Update refund status |
| `charge.dispute.created` | Alert admin, freeze order |
| `customer.subscription.deleted` | Handle subscription end |

---

## 📝 Frontend Integration (Example)

```javascript
// React/Next.js example
import { loadStripe } from '@stripe/stripe-js';
import { Elements, CardElement, useStripe, useElements } from '@stripe/react-stripe-js';

const stripePromise = loadStripe('pk_test_xxx');

function CheckoutForm({ orderId }) {
    const stripe = useStripe();
    const elements = useElements();

    const handleSubmit = async (e) => {
        e.preventDefault();

        // 1. Create payment intent
        const response = await fetch(`/api/v1/payments/create-intent/${orderId}`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${token}` }
        });
        const { data } = await response.json();

        // 2. Confirm payment
        const result = await stripe.confirmCardPayment(data.client_secret, {
            payment_method: {
                card: elements.getElement(CardElement),
            }
        });

        if (result.error) {
            // Show error
        } else if (result.paymentIntent.status === 'succeeded') {
            // Payment successful!
        }
    };

    return (
        <form onSubmit={handleSubmit}>
            <CardElement />
            <button>Pay Now</button>
        </form>
    );
}
```

---

## 📝 Exercises

1. **Implement saved payment methods** - Let users save cards

2. **Add Apple Pay / Google Pay** - Alternative payment methods

3. **Create payment retry logic** - For failed payments

4. **Build a payment dashboard** - Show transaction history

---

## 🔜 Next Chapter

In **Chapter 10: Testing Strategies**, we'll:
- Write unit tests for services
- Create integration tests with testcontainers
- Implement API testing
- Set up test coverage reporting

---

## 📚 Additional Resources

- [Stripe Documentation](https://stripe.com/docs)
- [Stripe Go SDK](https://github.com/stripe/stripe-go)
- [Stripe Webhooks Guide](https://stripe.com/docs/webhooks)
- [PCI Compliance](https://stripe.com/docs/security/guide)

