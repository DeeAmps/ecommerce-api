# Chapter 8: Order Processing

> **Branch:** `chapter-08-order-processing`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Convert shopping carts to orders
- Implement order status workflow/state machine
- Handle inventory deduction atomically
- Build order history tracking
- Create order management for users and admins

---

## 📚 Prerequisites

- Completed Chapters 1-7
- Shopping cart implementation working
- User addresses in database

---

## 📦 Order Processing Overview

### Order Status Workflow

```
                          ┌─────────────┐
                          │   PENDING   │ ← Order created
                          └──────┬──────┘
                                 │
                    ┌────────────┴────────────┐
                    │                         │
                    ▼                         ▼
             ┌─────────────┐          ┌─────────────┐
             │    PAID     │          │  CANCELLED  │
             └──────┬──────┘          └─────────────┘
                    │
                    ▼
             ┌─────────────┐
             │ PROCESSING  │
             └──────┬──────┘
                    │
                    ▼
             ┌─────────────┐
             │   SHIPPED   │
             └──────┬──────┘
                    │
                    ▼
             ┌─────────────┐
             │  DELIVERED  │
             └──────┬──────┘
                    │
                    ▼
             ┌─────────────┐
             │  REFUNDED   │ (optional)
             └─────────────┘
```

### Valid Status Transitions

| From | To |
|------|-----|
| pending | paid, cancelled |
| paid | processing, cancelled, refunded |
| processing | shipped, cancelled |
| shipped | delivered |
| delivered | refunded |

---

## 📖 API Endpoints

### Create Order (from cart)
```bash
POST /api/v1/orders
Authorization: Bearer <token>

{
    "shipping_address_id": "uuid",
    "billing_address_id": "uuid",
    "payment_method_id": "pm_xxx",
    "customer_notes": "Please leave at door"
}

# Response: 201 Created
{
    "success": true,
    "data": {
        "id": "uuid",
        "order_number": "ORD-20240115-000001-1234",
        "status": "pending",
        "payment_status": "pending",
        "total": "164.97",
        "items": [...],
        ...
    }
}
```

### Get Order
```bash
GET /api/v1/orders/{id-or-order-number}
```

### List User Orders
```bash
GET /api/v1/orders?page=1&page_size=10
```

### Cancel Order
```bash
POST /api/v1/orders/{id}/cancel

{
    "reason": "Changed my mind"
}
```

### Update Status (Admin)
```bash
PATCH /api/v1/orders/{id}/status
Authorization: Bearer <admin-token>

{
    "status": "shipped",
    "tracking_number": "1Z999AA10123456784",
    "tracking_url": "https://ups.com/track/..."
}
```

### Get Order Stats (Admin)
```bash
GET /api/v1/orders/admin/stats

{
    "total_orders": 1250,
    "total_revenue": "156789.50",
    "pending_orders": 23,
    "processing_orders": 45,
    "shipped_orders": 12,
    "delivered_orders": 1150
}
```

---

## 🔧 Implementation Details

### Creating Order from Cart (Transaction)

```go
func (s *OrderService) CreateFromCart(ctx context.Context, userID uuid.UUID, req *CreateOrderRequest) (*Order, error) {
    // Start transaction
    tx, err := s.db.Begin(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback(ctx)

    // 1. Get cart
    cart, err := s.cartRepo.GetByUserID(ctx, userID)
    if err != nil {
        return nil, err
    }

    // 2. Create order
    order := &Order{
        UserID: userID,
        Status: OrderStatusPending,
        // ... calculate totals
    }
    s.orderRepo.Create(ctx, order)

    // 3. Create order items and reserve stock
    for _, item := range cart.Items {
        // Atomically decrement stock
        err := s.productRepo.DecrementStock(ctx, item.ProductID, item.Quantity)
        if err != nil {
            return nil, ErrInsufficientStock
        }

        // Create order item snapshot
        s.orderRepo.CreateOrderItem(ctx, &OrderItem{
            OrderID:     order.ID,
            ProductName: item.Product.Name,  // Snapshot!
            UnitPrice:   item.UnitPrice,     // Price at purchase
            // ...
        })
    }

    // 4. Deactivate cart
    s.cartRepo.DeactivateCart(ctx, cart.ID)

    // 5. Commit transaction
    if err := tx.Commit(ctx); err != nil {
        return nil, err
    }

    return order, nil
}
```

### Status Transition Validation

```go
func (o *Order) CanTransitionTo(status OrderStatus) bool {
    validTransitions := map[OrderStatus][]OrderStatus{
        OrderStatusPending:    {OrderStatusPaid, OrderStatusCancelled},
        OrderStatusPaid:       {OrderStatusProcessing, OrderStatusCancelled, OrderStatusRefunded},
        OrderStatusProcessing: {OrderStatusShipped, OrderStatusCancelled},
        OrderStatusShipped:    {OrderStatusDelivered},
        OrderStatusDelivered:  {OrderStatusRefunded},
        OrderStatusCancelled:  {},
        OrderStatusRefunded:   {},
    }

    allowed, exists := validTransitions[o.Status]
    if !exists {
        return false
    }

    for _, s := range allowed {
        if s == status {
            return true
        }
    }
    return false
}
```

### Order Number Generation

```sql
-- Database function for unique order numbers
-- Format: ORD-YYYYMMDD-XXXXXX-RRRR
CREATE OR REPLACE FUNCTION generate_order_number()
RETURNS VARCHAR(50) AS $$
DECLARE
    v_date_part VARCHAR(8);
    v_sequence_part VARCHAR(6);
    v_random_part VARCHAR(4);
BEGIN
    v_date_part := TO_CHAR(NOW(), 'YYYYMMDD');
    v_sequence_part := LPAD(NEXTVAL('order_number_seq')::TEXT, 6, '0');
    v_random_part := LPAD(FLOOR(RANDOM() * 10000)::TEXT, 4, '0');
    
    RETURN 'ORD-' || v_date_part || '-' || v_sequence_part || '-' || v_random_part;
END;
$$ LANGUAGE plpgsql;
```

### Cancellation with Stock Restoration

```go
func (s *OrderService) cancelOrder(ctx context.Context, order *Order, reason string) error {
    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx)

    // Restore stock for each item
    for _, item := range order.Items {
        if item.ProductID != nil {
            product, err := s.productRepo.GetByID(ctx, *item.ProductID)
            if err == nil {
                newStock := product.StockQuantity + item.Quantity
                s.productRepo.UpdateStock(ctx, *item.ProductID, newStock)
            }
        }
    }

    // Cancel the order
    s.orderRepo.Cancel(ctx, order.ID, reason)

    return tx.Commit(ctx)
}
```

---

## 🎯 Best Practices

### 1. Denormalize Order Data
```go
// Store product snapshot, not just references
type OrderItem struct {
    ProductID       *uuid.UUID      // Can be deleted
    ProductName     string          // Snapshot
    ProductSKU      string          // Snapshot
    ProductImageURL *string         // Snapshot
    UnitPrice       decimal.Decimal // Price at purchase
}
```

### 2. Use Database Transactions
```go
// All order creation must be atomic
tx, _ := db.Begin(ctx)
defer tx.Rollback(ctx)

// Create order
// Create items
// Decrement stock
// Deactivate cart

tx.Commit(ctx)
```

### 3. Track Status History
```go
// Always record who/when/why
s.orderRepo.AddStatusHistory(ctx, orderID, newStatus, notes, updatedByUserID)
```

### 4. Validate Ownership
```go
// Users can only see their own orders
func (s *OrderService) ValidateOrderOwnership(ctx context.Context, orderID, userID uuid.UUID) error {
    order, err := s.orderRepo.GetByID(ctx, orderID)
    if err != nil {
        return err
    }
    if order.UserID != userID {
        return ErrOrderNotFound  // Don't leak info
    }
    return nil
}
```

---

## 📝 Exercises

1. **Add order refunds** - Partial and full refund support

2. **Implement order notifications** - Email on status change

3. **Add order notes** - Internal notes for staff

4. **Create order export** - CSV/PDF export for reports

---

## 🔜 Next Chapter

In **Chapter 9: Payment Integration**, we'll:
- Integrate Stripe for payments
- Handle payment webhooks
- Implement idempotent payment processing
- Add refund functionality

---

## 📚 Additional Resources

- [E-commerce Order Management](https://www.shopify.com/encyclopedia/order-management)
- [Database Transactions](https://www.postgresql.org/docs/current/tutorial-transactions.html)
- [State Machine Pattern](https://refactoring.guru/design-patterns/state)

