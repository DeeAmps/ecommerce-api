// Package models - Cart Models
//
// Chapter 7: Shopping Cart
// ========================
// Cart management for users and guests

package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Cart represents a shopping cart
type Cart struct {
	ID        uuid.UUID  `json:"id"`
	UserID    *uuid.UUID `json:"user_id,omitempty"`
	SessionID *string    `json:"session_id,omitempty"`
	IsActive  bool       `json:"is_active"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	// Computed fields
	Items      []CartItem      `json:"items,omitempty"`
	TotalItems int             `json:"total_items"`
	Subtotal   decimal.Decimal `json:"subtotal"`
}

// CartItem represents an item in the cart
type CartItem struct {
	ID        uuid.UUID       `json:"id"`
	CartID    uuid.UUID       `json:"cart_id"`
	ProductID uuid.UUID       `json:"product_id"`
	Quantity  int             `json:"quantity"`
	UnitPrice decimal.Decimal `json:"unit_price"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	// Related product info (loaded separately)
	Product *Product `json:"product,omitempty"`
}

// TotalPrice returns the total price for this cart item
func (ci *CartItem) TotalPrice() decimal.Decimal {
	return ci.UnitPrice.Mul(decimal.NewFromInt(int64(ci.Quantity)))
}

// CalculateTotals calculates cart totals from items
func (c *Cart) CalculateTotals() {
	c.TotalItems = 0
	c.Subtotal = decimal.Zero

	for _, item := range c.Items {
		c.TotalItems += item.Quantity
		c.Subtotal = c.Subtotal.Add(item.TotalPrice())
	}
}

// IsEmpty returns true if the cart has no items
func (c *Cart) IsEmpty() bool {
	return len(c.Items) == 0
}

// FindItem finds an item in the cart by product ID
func (c *Cart) FindItem(productID uuid.UUID) *CartItem {
	for i := range c.Items {
		if c.Items[i].ProductID == productID {
			return &c.Items[i]
		}
	}
	return nil
}

// AddToCartRequest represents the payload for adding an item to cart
type AddToCartRequest struct {
	ProductID string `json:"product_id" validate:"required,uuid"`
	Quantity  int    `json:"quantity" validate:"required,min=1,max=99"`
}

// UpdateCartItemRequest represents the payload for updating cart item quantity
type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" validate:"required,min=0,max=99"`
}

// CartResponse is the response format for cart operations
type CartResponse struct {
	ID         uuid.UUID          `json:"id"`
	Items      []CartItemResponse `json:"items"`
	TotalItems int                `json:"total_items"`
	Subtotal   string             `json:"subtotal"`
	Currency   string             `json:"currency"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

// CartItemResponse is the response format for cart items
type CartItemResponse struct {
	ID         uuid.UUID `json:"id"`
	ProductID  uuid.UUID `json:"product_id"`
	Name       string    `json:"name"`
	SKU        string    `json:"sku"`
	ImageURL   string    `json:"image_url,omitempty"`
	Quantity   int       `json:"quantity"`
	UnitPrice  string    `json:"unit_price"`
	TotalPrice string    `json:"total_price"`
	InStock    bool      `json:"in_stock"`
}

// ToResponse converts a Cart to CartResponse
func (c *Cart) ToResponse() *CartResponse {
	items := make([]CartItemResponse, len(c.Items))
	for i, item := range c.Items {
		items[i] = CartItemResponse{
			ID:         item.ID,
			ProductID:  item.ProductID,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice.StringFixed(2),
			TotalPrice: item.TotalPrice().StringFixed(2),
			InStock:    true, // Should be calculated from product
		}
		if item.Product != nil {
			items[i].Name = item.Product.Name
			items[i].SKU = item.Product.SKU
			if primary := item.Product.PrimaryImage(); primary != nil {
				items[i].ImageURL = primary.URL
			}
			items[i].InStock = item.Product.IsInStock()
		}
	}

	c.CalculateTotals()

	return &CartResponse{
		ID:         c.ID,
		Items:      items,
		TotalItems: c.TotalItems,
		Subtotal:   c.Subtotal.StringFixed(2),
		Currency:   "USD",
		CreatedAt:  c.CreatedAt,
		UpdatedAt:  c.UpdatedAt,
	}
}

