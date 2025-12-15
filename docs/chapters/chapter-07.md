# Chapter 7: Shopping Cart

> **Branch:** `chapter-07-shopping-cart`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Build cart management for authenticated and guest users
- Handle session-based carts with cookies
- Implement cart persistence and expiration
- Calculate totals with tax and shipping
- Merge guest carts after user login

---

## 📚 Prerequisites

- Completed Chapters 1-6
- Understanding of cookies and sessions
- Products created in database

---

## 🛒 Shopping Cart Overview

### Cart Types

| Type | Storage | Expiration | Use Case |
|------|---------|------------|----------|
| User Cart | `user_id` | Never | Logged-in users |
| Guest Cart | `session_id` | 7 days | Anonymous visitors |

### Cart Flow

```
┌──────────────────────────────────────────────────────────┐
│                     Guest User                            │
│  ┌──────┐    ┌──────────┐    ┌──────────┐               │
│  │Browse│───▶│Add to    │───▶│Guest Cart│               │
│  │      │    │Cart      │    │(session) │               │
│  └──────┘    └──────────┘    └────┬─────┘               │
│                                    │                      │
│                              ┌─────▼─────┐               │
│                              │   Login   │               │
│                              └─────┬─────┘               │
│                                    │                      │
│  ┌─────────────────────────────────▼───────────────────┐ │
│  │              Merge Guest Cart → User Cart            │ │
│  └─────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────┘
```

---

## 📖 API Endpoints

### Get Cart
```bash
GET /api/v1/cart
# Headers: X-Session-ID: <session-id> (for guests)
# or Authorization: Bearer <token> (for users)
```

### Add Item
```bash
POST /api/v1/cart/items
Content-Type: application/json

{
    "product_id": "uuid",
    "quantity": 2
}
```

### Update Quantity
```bash
PUT /api/v1/cart/items/{productId}
Content-Type: application/json

{
    "quantity": 3
}
```

### Remove Item
```bash
DELETE /api/v1/cart/items/{productId}
```

### Clear Cart
```bash
DELETE /api/v1/cart
```

### Get Summary (for checkout)
```bash
GET /api/v1/cart/summary

# Response
{
    "cart_id": "uuid",
    "item_count": 3,
    "total_items": 5,
    "subtotal": "149.97",
    "tax": "15.00",
    "shipping": "0.00",
    "total": "164.97",
    "currency": "USD"
}
```

### Validate for Checkout
```bash
POST /api/v1/cart/validate

# Response
{
    "valid": true,
    "warnings": []
}

# Or with issues
{
    "valid": false,
    "warnings": [
        "Insufficient stock for iPhone 15 (requested: 5)",
        "Price changed for AirPods (was: $199.00, now: $179.00)"
    ]
}
```

### Merge Guest Cart (after login)
```bash
POST /api/v1/cart/merge
Authorization: Bearer <token>
X-Session-ID: <guest-session-id>
```

---

## 🔧 Implementation Details

### Session Management

```go
func (h *CartHandler) getCartIdentifiers(r *http.Request) (*uuid.UUID, *string) {
    // 1. Try authenticated user first
    claims := middleware.GetClaimsFromContext(r.Context())
    if claims != nil {
        return &claims.UserID, nil
    }

    // 2. Fall back to session ID
    sessionID := r.Header.Get("X-Session-ID")
    if sessionID == "" {
        if cookie, err := r.Cookie("session_id"); err == nil {
            sessionID = cookie.Value
        }
    }

    if sessionID != "" {
        return nil, &sessionID
    }

    return nil, nil
}
```

### Cart Summary Calculation

```go
func (s *CartService) GetCartSummary(ctx context.Context, cartID uuid.UUID) (*CartSummary, error) {
    cart, err := s.GetCartByID(ctx, cartID)
    if err != nil {
        return nil, err
    }

    summary := &CartSummary{
        CartID:     cart.ID,
        Subtotal:   cart.Subtotal,
    }

    // Calculate tax (10%)
    taxRate := decimal.NewFromFloat(0.10)
    summary.Tax = cart.Subtotal.Mul(taxRate).Round(2)

    // Free shipping over $100
    if cart.Subtotal.LessThan(decimal.NewFromInt(100)) {
        summary.Shipping = decimal.NewFromFloat(9.99)
    }

    summary.Total = cart.Subtotal.Add(summary.Tax).Add(summary.Shipping)
    return summary, nil
}
```

### Stock Validation

```go
func (s *CartService) ValidateCartForCheckout(ctx context.Context, cartID uuid.UUID) (*models.Cart, []string, error) {
    cart, err := s.GetCartByID(ctx, cartID)
    if err != nil {
        return nil, nil, err
    }

    var warnings []string

    for _, item := range cart.Items {
        // Check if product still exists and is active
        product, err := s.productRepo.GetByID(ctx, item.ProductID)
        if err != nil {
            warnings = append(warnings, fmt.Sprintf("Product %s is no longer available", item.Product.Name))
            continue
        }

        // Check stock
        available, _ := s.productRepo.CheckStock(ctx, item.ProductID, item.Quantity)
        if !available {
            warnings = append(warnings, fmt.Sprintf("Insufficient stock for %s", product.Name))
        }

        // Check price changes
        if !item.UnitPrice.Equal(product.Price) {
            warnings = append(warnings, fmt.Sprintf("Price changed for %s", product.Name))
        }
    }

    return cart, warnings, nil
}
```

### Cart Merging (Database Function)

```sql
-- Called when user logs in with a guest cart
CREATE OR REPLACE FUNCTION merge_guest_cart_to_user(
    p_session_id VARCHAR(255),
    p_user_id UUID
) RETURNS UUID AS $$
DECLARE
    v_guest_cart_id UUID;
    v_user_cart_id UUID;
BEGIN
    -- Find guest cart
    SELECT id INTO v_guest_cart_id
    FROM carts
    WHERE session_id = p_session_id AND is_active = TRUE;
    
    -- Find user cart
    SELECT id INTO v_user_cart_id
    FROM carts
    WHERE user_id = p_user_id AND is_active = TRUE;
    
    IF v_user_cart_id IS NULL THEN
        -- Assign guest cart to user
        UPDATE carts SET user_id = p_user_id, session_id = NULL
        WHERE id = v_guest_cart_id;
        RETURN v_guest_cart_id;
    ELSE
        -- Merge items (add quantities for existing products)
        INSERT INTO cart_items (cart_id, product_id, quantity, unit_price)
        SELECT v_user_cart_id, product_id, quantity, unit_price
        FROM cart_items WHERE cart_id = v_guest_cart_id
        ON CONFLICT (cart_id, product_id) 
        DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity;
        
        -- Deactivate guest cart
        UPDATE carts SET is_active = FALSE WHERE id = v_guest_cart_id;
        RETURN v_user_cart_id;
    END IF;
END;
$$ LANGUAGE plpgsql;
```

---

## 🎯 Best Practices

### 1. Always Validate Stock
```go
// Before adding to cart
available, err := s.productRepo.CheckStock(ctx, productID, quantity)
if !available {
    return nil, ErrInsufficientStock
}
```

### 2. Handle Price Changes
```go
// Store price at time of adding
_, err = s.cartRepo.AddItem(ctx, cart.ID, productID, quantity, product.Price)

// Warn user if price changed during checkout
```

### 3. Clean Up Expired Carts
```go
// Run as background job
func (s *CartService) CleanupExpiredCarts(ctx context.Context) (int64, error) {
    return s.cartRepo.CleanupExpiredCarts(ctx)
}
```

### 4. Use Database Constraints
```sql
-- Ensure unique product per cart
CONSTRAINT cart_items_unique_product UNIQUE (cart_id, product_id)

-- Use UPSERT for adding items
ON CONFLICT (cart_id, product_id) 
DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
```

---

## 📝 Exercises

1. **Add quantity limits** - Max 10 items per product

2. **Implement saved carts** - Allow users to save carts for later

3. **Add discount codes** - Apply coupon codes to cart

4. **Cart abandonment** - Track and email users with abandoned carts

---

## 🔜 Next Chapter

In **Chapter 8: Order Processing**, we'll:
- Convert carts to orders
- Handle order status workflow
- Manage inventory deduction
- Implement order history

---

## 📚 Additional Resources

- [E-commerce Cart Best Practices](https://baymard.com/checkout-usability)
- [Session Management Security](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)

