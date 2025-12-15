// Package models - Order Models
//
// Chapter 8: Order Processing
// ===========================
// Order management and fulfillment

package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusPaid       OrderStatus = "paid"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
)

// PaymentStatus represents the payment status
type PaymentStatus string

const (
	PaymentStatusPending           PaymentStatus = "pending"
	PaymentStatusProcessing        PaymentStatus = "processing"
	PaymentStatusSucceeded         PaymentStatus = "succeeded"
	PaymentStatusFailed            PaymentStatus = "failed"
	PaymentStatusRefunded          PaymentStatus = "refunded"
	PaymentStatusPartiallyRefunded PaymentStatus = "partially_refunded"
)

// PaymentMethod represents the payment method used
type PaymentMethod string

const (
	PaymentMethodCreditCard     PaymentMethod = "credit_card"
	PaymentMethodDebitCard      PaymentMethod = "debit_card"
	PaymentMethodPayPal         PaymentMethod = "paypal"
	PaymentMethodStripe         PaymentMethod = "stripe"
	PaymentMethodBankTransfer   PaymentMethod = "bank_transfer"
	PaymentMethodCashOnDelivery PaymentMethod = "cash_on_delivery"
)

// Order represents a customer order
type Order struct {
	ID              uuid.UUID       `json:"id"`
	OrderNumber     string          `json:"order_number"`
	UserID          uuid.UUID       `json:"user_id"`
	Status          OrderStatus     `json:"status"`
	PaymentStatus   PaymentStatus   `json:"payment_status"`
	PaymentMethod   *PaymentMethod  `json:"payment_method,omitempty"`
	PaymentIntentID *string         `json:"payment_intent_id,omitempty"`

	// Pricing
	Subtotal       decimal.Decimal `json:"subtotal"`
	DiscountAmount decimal.Decimal `json:"discount_amount"`
	TaxAmount      decimal.Decimal `json:"tax_amount"`
	ShippingAmount decimal.Decimal `json:"shipping_amount"`
	Total          decimal.Decimal `json:"total"`
	Currency       string          `json:"currency"`

	// Shipping Address (denormalized)
	ShippingFirstName    string  `json:"shipping_first_name"`
	ShippingLastName     string  `json:"shipping_last_name"`
	ShippingCompany      *string `json:"shipping_company,omitempty"`
	ShippingAddressLine1 string  `json:"shipping_address_line1"`
	ShippingAddressLine2 *string `json:"shipping_address_line2,omitempty"`
	ShippingCity         string  `json:"shipping_city"`
	ShippingState        *string `json:"shipping_state,omitempty"`
	ShippingPostalCode   string  `json:"shipping_postal_code"`
	ShippingCountry      string  `json:"shipping_country"`
	ShippingPhone        *string `json:"shipping_phone,omitempty"`

	// Billing Address (denormalized)
	BillingFirstName    string  `json:"billing_first_name"`
	BillingLastName     string  `json:"billing_last_name"`
	BillingCompany      *string `json:"billing_company,omitempty"`
	BillingAddressLine1 string  `json:"billing_address_line1"`
	BillingAddressLine2 *string `json:"billing_address_line2,omitempty"`
	BillingCity         string  `json:"billing_city"`
	BillingState        *string `json:"billing_state,omitempty"`
	BillingPostalCode   string  `json:"billing_postal_code"`
	BillingCountry      string  `json:"billing_country"`
	BillingPhone        *string `json:"billing_phone,omitempty"`

	// Notes
	CustomerNotes *string `json:"customer_notes,omitempty"`
	InternalNotes *string `json:"internal_notes,omitempty"`

	// Tracking
	TrackingNumber *string `json:"tracking_number,omitempty"`
	TrackingURL    *string `json:"tracking_url,omitempty"`

	// Timestamps
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	ShippedAt   *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Related data
	Items         []OrderItem         `json:"items,omitempty"`
	StatusHistory []OrderStatusChange `json:"status_history,omitempty"`
	User          *User               `json:"user,omitempty"`
}

// OrderItem represents a line item in an order
type OrderItem struct {
	ID              uuid.UUID       `json:"id"`
	OrderID         uuid.UUID       `json:"order_id"`
	ProductID       *uuid.UUID      `json:"product_id,omitempty"`
	ProductName     string          `json:"product_name"`
	ProductSKU      string          `json:"product_sku"`
	ProductImageURL *string         `json:"product_image_url,omitempty"`
	Quantity        int             `json:"quantity"`
	UnitPrice       decimal.Decimal `json:"unit_price"`
	TotalPrice      decimal.Decimal `json:"total_price"`
	CreatedAt       time.Time       `json:"created_at"`
}

// OrderStatusChange represents a status change in the order history
type OrderStatusChange struct {
	ID        uuid.UUID   `json:"id"`
	OrderID   uuid.UUID   `json:"order_id"`
	Status    OrderStatus `json:"status"`
	Notes     *string     `json:"notes,omitempty"`
	CreatedBy *uuid.UUID  `json:"created_by,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
}

// CanTransitionTo checks if the order can transition to the given status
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

// IsCancellable checks if the order can be cancelled
func (o *Order) IsCancellable() bool {
	return o.CanTransitionTo(OrderStatusCancelled)
}

// IsRefundable checks if the order can be refunded
func (o *Order) IsRefundable() bool {
	return o.Status == OrderStatusPaid || o.Status == OrderStatusDelivered
}

// CreateOrderRequest represents the checkout request
type CreateOrderRequest struct {
	ShippingAddressID string  `json:"shipping_address_id" validate:"required,uuid"`
	BillingAddressID  string  `json:"billing_address_id" validate:"required,uuid"`
	PaymentMethodID   string  `json:"payment_method_id" validate:"required"`
	CustomerNotes     *string `json:"customer_notes,omitempty" validate:"omitempty,max=500"`
}

// UpdateOrderStatusRequest represents a status update request
type UpdateOrderStatusRequest struct {
	Status         string  `json:"status" validate:"required,oneof=processing shipped delivered cancelled"`
	Notes          *string `json:"notes,omitempty" validate:"omitempty,max=500"`
	TrackingNumber *string `json:"tracking_number,omitempty" validate:"omitempty,max=100"`
	TrackingURL    *string `json:"tracking_url,omitempty" validate:"omitempty,url,max=500"`
}

// OrderFilter represents filtering options for order queries
type OrderFilter struct {
	UserID        *uuid.UUID     `json:"user_id,omitempty"`
	Status        *OrderStatus   `json:"status,omitempty"`
	PaymentStatus *PaymentStatus `json:"payment_status,omitempty"`
	DateFrom      *time.Time     `json:"date_from,omitempty"`
	DateTo        *time.Time     `json:"date_to,omitempty"`
	Search        string         `json:"search,omitempty"`
}

