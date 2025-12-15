# Chapter 23: Order Service

## Learning Objectives

By the end of this chapter, you will:
- Build an Order microservice with the Saga pattern
- Implement distributed transaction management
- Handle compensation logic for failures
- Orchestrate multiple service calls

## Introduction

The Order Service is the heart of our e-commerce platform. It orchestrates the checkout process, coordinating with Product, Payment, and Notification services.

## The Saga Pattern

When creating an order, we need to:
1. Validate items and check stock
2. Reserve inventory
3. Create payment intent
4. Confirm order

If any step fails, we must compensate (rollback) previous steps.

```
┌─────────────────────────────────────────────────────────────────┐
│                      Order Creation Saga                        │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐    │
│  │  Check   │───▶│ Reserve  │───▶│ Create   │───▶│ Confirm  │    │
│  │  Stock   │   │  Stock   │   │ Payment  │   │  Order   │    │
│  └────┬─────┘   └────┬─────┘   └────┬─────┘   └──────────┘    │
│       │              │              │                          │
│       │ fail         │ fail         │ fail                     │
│       ▼              ▼              ▼                          │
│  ┌──────────┐   ┌──────────┐   ┌──────────┐                   │
│  │  Abort   │◀──│ Release  │◀──│  Cancel  │                   │
│  │          │   │  Stock   │   │ Payment  │                   │
│  └──────────┘   └──────────┘   └──────────┘                   │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## Order Repository

```go
type Order struct {
    ID              string
    OrderNumber     string
    UserID          string
    Items           []OrderItem
    ShippingAddress Address
    BillingAddress  Address
    Subtotal        decimal.Decimal
    Tax             decimal.Decimal
    ShippingCost    decimal.Decimal
    Total           decimal.Decimal
    Status          string
    PaymentStatus   string
    PaymentIntentID string
    CreatedAt       time.Time
}

type OrderRepository interface {
    Create(ctx context.Context, order *Order) error
    GetByID(ctx context.Context, id string) (*Order, error)
    UpdateStatus(ctx context.Context, id string, status string) error
    UpdatePaymentStatus(ctx context.Context, id string, status, intentID string) error
}
```

## Order Service with Saga

```go
func (s *OrderService) CreateOrder(ctx context.Context, input *CreateOrderInput) (*CreateOrderResult, error) {
    // Step 1: Check stock availability
    available, err := s.productClient.CheckStock(ctx, stockItems)
    if err != nil || !available {
        return nil, fmt.Errorf("insufficient stock")
    }

    // Step 2: Create order record
    order := &Order{...}
    if err := s.repo.Create(ctx, order); err != nil {
        return nil, err
    }

    // Step 3: Reserve stock (Saga step with compensation)
    reservationID, err := s.productClient.ReserveStock(ctx, order.ID, stockItems)
    if err != nil {
        // Compensate: Update order status to cancelled
        s.repo.UpdateStatus(ctx, order.ID, OrderStatusCancelled)
        return nil, fmt.Errorf("failed to reserve stock")
    }

    // Step 4: Create payment intent (Saga step with compensation)
    paymentIntent, err := s.paymentClient.CreatePaymentIntent(ctx, order.ID, total, "usd")
    if err != nil {
        // Compensate: Release stock reservation
        s.productClient.ReleaseStock(ctx, reservationID)
        s.repo.UpdateStatus(ctx, order.ID, OrderStatusCancelled)
        return nil, fmt.Errorf("failed to create payment")
    }

    return &CreateOrderResult{
        Order:        order,
        ClientSecret: paymentIntent.ClientSecret,
    }, nil
}
```

## Service Clients

```go
type ProductClient interface {
    CheckStock(ctx context.Context, items []StockCheckItem) (bool, error)
    ReserveStock(ctx context.Context, orderID string, items []StockCheckItem) (string, error)
    ReleaseStock(ctx context.Context, reservationID string) error
    GetProduct(ctx context.Context, productID string) (*ProductInfo, error)
}

type PaymentClient interface {
    CreatePaymentIntent(ctx context.Context, orderID string, amount decimal.Decimal, currency string) (*PaymentIntent, error)
    CancelPaymentIntent(ctx context.Context, paymentIntentID string) error
}

type NotificationClient interface {
    SendOrderConfirmation(ctx context.Context, userID, orderID string) error
    SendOrderShipped(ctx context.Context, userID, orderID, trackingNumber string) error
}
```

## Order Status State Machine

```
pending ──────────▶ confirmed ──────────▶ processing
   │                    │                     │
   │                    │                     │
   ▼                    ▼                     ▼
cancelled ◀────────────┴─────────────────── shipped
                                              │
                                              ▼
                                          delivered
                                              │
                                              ▼
                                          refunded
```

### Status Validation

```go
func (s *OrderService) isValidStatusTransition(current, next string) bool {
    validTransitions := map[string][]string{
        OrderStatusPending:    {OrderStatusConfirmed, OrderStatusCancelled},
        OrderStatusConfirmed:  {OrderStatusProcessing, OrderStatusShipped, OrderStatusCancelled},
        OrderStatusProcessing: {OrderStatusShipped, OrderStatusCancelled},
        OrderStatusShipped:    {OrderStatusDelivered},
        OrderStatusDelivered:  {OrderStatusRefunded},
    }

    allowed, ok := validTransitions[current]
    if !ok {
        return false
    }

    for _, status := range allowed {
        if status == next {
            return true
        }
    }
    return false
}
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/orders | Create a new order |
| GET | /api/v1/orders | List all orders |
| GET | /api/v1/orders/{id} | Get order by ID |
| GET | /api/v1/orders/number/{num} | Get order by number |
| PUT | /api/v1/orders/{id}/status | Update order status |
| POST | /api/v1/orders/{id}/payment | Process payment |
| POST | /api/v1/orders/{id}/ship | Ship order |
| POST | /api/v1/orders/{id}/cancel | Cancel order |
| GET | /api/v1/users/{id}/orders | List user's orders |

## Running the Service

```bash
# Start dependencies
docker compose up -d postgres

# Run the Order Service
cd services/order
go run main.go

# gRPC server: localhost:50052
# HTTP server: localhost:8082
```

## Testing the Flow

```bash
# Create an order
curl -X POST http://localhost:8082/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user-123",
    "items": [
      {"product_id": "prod-abc", "quantity": 2}
    ],
    "shipping_address": {
      "first_name": "John",
      "last_name": "Doe",
      "address_line1": "123 Main St",
      "city": "New York",
      "state": "NY",
      "postal_code": "10001",
      "country": "US"
    },
    "billing_address": {...}
  }'

# Process payment
curl -X POST http://localhost:8082/api/v1/orders/{id}/payment \
  -H "Content-Type: application/json" \
  -d '{"payment_intent_id": "pi_xxx"}'

# Ship order
curl -X POST http://localhost:8082/api/v1/orders/{id}/ship \
  -H "Content-Type: application/json" \
  -d '{"tracking_number": "1Z999AA10123456784", "carrier": "UPS"}'
```

## Exercises

1. **Implement retries**: Add retry logic with exponential backoff for service calls
2. **Add events**: Publish domain events for order state changes
3. **Implement refunds**: Add refund functionality with compensation logic
4. **Add webhooks**: Implement webhook delivery for order status changes

## Summary

In this chapter, we built an Order Service that:
- Orchestrates the checkout process across multiple services
- Implements the Saga pattern for distributed transactions
- Handles compensation logic for failures
- Validates order status transitions

## Next Steps

In Chapter 24, we'll build the Payment Service with PCI compliance considerations.

