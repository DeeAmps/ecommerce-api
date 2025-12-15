// Package order - Order Domain Entity
//
// Chapter 16: Domain-Driven Design
// ================================
// Order aggregate root and value objects

package order

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Domain errors
var (
	ErrEmptyOrder          = errors.New("order must have at least one item")
	ErrInvalidQuantity     = errors.New("quantity must be greater than zero")
	ErrOrderAlreadyPaid    = errors.New("order is already paid")
	ErrOrderCancelled      = errors.New("order has been cancelled")
	ErrCannotCancelOrder   = errors.New("cannot cancel order in current status")
	ErrInvalidTransition   = errors.New("invalid status transition")
	ErrNoShippingAddress   = errors.New("shipping address required")
)

// OrderStatus represents order lifecycle states
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusPaid       OrderStatus = "paid"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
)

// PaymentStatus represents payment states
type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusPaid     PaymentStatus = "paid"
	PaymentStatusFailed   PaymentStatus = "failed"
	PaymentStatusRefunded PaymentStatus = "refunded"
)

// Order is the aggregate root for the order domain
type Order struct {
	id              uuid.UUID
	orderNumber     string
	userID          uuid.UUID
	items           []OrderItem
	subtotal        Money
	tax             Money
	shippingCost    Money
	discount        Money
	total           Money
	status          OrderStatus
	paymentStatus   PaymentStatus
	paymentIntentID *string
	shippingAddress *Address
	billingAddress  *Address
	notes           string
	createdAt       time.Time
	updatedAt       time.Time
	paidAt          *time.Time
	shippedAt       *time.Time
	deliveredAt     *time.Time
	cancelledAt     *time.Time

	// Domain events
	events []DomainEvent
}

// NewOrder creates a new order
func NewOrder(userID uuid.UUID, items []OrderItem, shippingAddress *Address) (*Order, error) {
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}

	if shippingAddress == nil {
		return nil, ErrNoShippingAddress
	}

	now := time.Now()
	order := &Order{
		id:              uuid.New(),
		orderNumber:     generateOrderNumber(),
		userID:          userID,
		items:           items,
		status:          OrderStatusPending,
		paymentStatus:   PaymentStatusPending,
		shippingAddress: shippingAddress,
		createdAt:       now,
		updatedAt:       now,
		events:          make([]DomainEvent, 0),
	}

	order.calculateTotals()

	order.AddEvent(OrderCreatedEvent{
		OrderID:     order.id,
		OrderNumber: order.orderNumber,
		UserID:      userID,
		Total:       order.total.Amount(),
		CreatedAt:   now,
	})

	return order, nil
}

// Reconstitute creates an order from persisted data
func Reconstitute(
	id uuid.UUID,
	orderNumber string,
	userID uuid.UUID,
	items []OrderItem,
	subtotal, tax, shippingCost, discount, total Money,
	status OrderStatus,
	paymentStatus PaymentStatus,
	paymentIntentID *string,
	shippingAddress, billingAddress *Address,
	notes string,
	createdAt, updatedAt time.Time,
	paidAt, shippedAt, deliveredAt, cancelledAt *time.Time,
) *Order {
	return &Order{
		id:              id,
		orderNumber:     orderNumber,
		userID:          userID,
		items:           items,
		subtotal:        subtotal,
		tax:             tax,
		shippingCost:    shippingCost,
		discount:        discount,
		total:           total,
		status:          status,
		paymentStatus:   paymentStatus,
		paymentIntentID: paymentIntentID,
		shippingAddress: shippingAddress,
		billingAddress:  billingAddress,
		notes:           notes,
		createdAt:       createdAt,
		updatedAt:       updatedAt,
		paidAt:          paidAt,
		shippedAt:       shippedAt,
		deliveredAt:     deliveredAt,
		cancelledAt:     cancelledAt,
		events:          make([]DomainEvent, 0),
	}
}

// Getters
func (o *Order) ID() uuid.UUID              { return o.id }
func (o *Order) OrderNumber() string        { return o.orderNumber }
func (o *Order) UserID() uuid.UUID          { return o.userID }
func (o *Order) Items() []OrderItem         { return o.items }
func (o *Order) Subtotal() Money            { return o.subtotal }
func (o *Order) Tax() Money                 { return o.tax }
func (o *Order) ShippingCost() Money        { return o.shippingCost }
func (o *Order) Discount() Money            { return o.discount }
func (o *Order) Total() Money               { return o.total }
func (o *Order) Status() OrderStatus        { return o.status }
func (o *Order) PaymentStatus() PaymentStatus { return o.paymentStatus }
func (o *Order) PaymentIntentID() *string   { return o.paymentIntentID }
func (o *Order) ShippingAddress() *Address  { return o.shippingAddress }
func (o *Order) BillingAddress() *Address   { return o.billingAddress }
func (o *Order) Notes() string              { return o.notes }
func (o *Order) CreatedAt() time.Time       { return o.createdAt }
func (o *Order) UpdatedAt() time.Time       { return o.updatedAt }
func (o *Order) PaidAt() *time.Time         { return o.paidAt }
func (o *Order) ShippedAt() *time.Time      { return o.shippedAt }
func (o *Order) DeliveredAt() *time.Time    { return o.deliveredAt }
func (o *Order) CancelledAt() *time.Time    { return o.cancelledAt }

// calculateTotals calculates order totals
func (o *Order) calculateTotals() {
	subtotal := decimal.Zero
	for _, item := range o.items {
		subtotal = subtotal.Add(item.Total().Amount())
	}

	o.subtotal = Money{amount: subtotal, currency: "USD"}
	o.tax = Money{amount: subtotal.Mul(decimal.NewFromFloat(0.08)), currency: "USD"} // 8% tax
	o.shippingCost = Money{amount: decimal.NewFromFloat(9.99), currency: "USD"}
	o.discount = Money{amount: decimal.Zero, currency: "USD"}
	
	total := subtotal.Add(o.tax.Amount()).Add(o.shippingCost.Amount()).Sub(o.discount.Amount())
	o.total = Money{amount: total, currency: "USD"}
}

// CanTransitionTo checks if status transition is valid
func (o *Order) CanTransitionTo(newStatus OrderStatus) bool {
	transitions := map[OrderStatus][]OrderStatus{
		OrderStatusPending:    {OrderStatusConfirmed, OrderStatusCancelled},
		OrderStatusConfirmed:  {OrderStatusPaid, OrderStatusCancelled},
		OrderStatusPaid:       {OrderStatusProcessing, OrderStatusRefunded},
		OrderStatusProcessing: {OrderStatusShipped, OrderStatusCancelled},
		OrderStatusShipped:    {OrderStatusDelivered},
		OrderStatusDelivered:  {OrderStatusRefunded},
	}

	allowedTransitions, ok := transitions[o.status]
	if !ok {
		return false
	}

	for _, allowed := range allowedTransitions {
		if allowed == newStatus {
			return true
		}
	}
	return false
}

// Confirm confirms the order
func (o *Order) Confirm() error {
	if !o.CanTransitionTo(OrderStatusConfirmed) {
		return ErrInvalidTransition
	}

	o.status = OrderStatusConfirmed
	o.updatedAt = time.Now()

	o.AddEvent(OrderConfirmedEvent{
		OrderID:     o.id,
		ConfirmedAt: o.updatedAt,
	})

	return nil
}

// MarkAsPaid marks the order as paid
func (o *Order) MarkAsPaid(paymentIntentID string) error {
	if o.paymentStatus == PaymentStatusPaid {
		return ErrOrderAlreadyPaid
	}

	if o.status == OrderStatusCancelled {
		return ErrOrderCancelled
	}

	now := time.Now()
	o.status = OrderStatusPaid
	o.paymentStatus = PaymentStatusPaid
	o.paymentIntentID = &paymentIntentID
	o.paidAt = &now
	o.updatedAt = now

	o.AddEvent(OrderPaidEvent{
		OrderID:         o.id,
		PaymentIntentID: paymentIntentID,
		Amount:          o.total.Amount(),
		PaidAt:          now,
	})

	return nil
}

// StartProcessing starts order processing
func (o *Order) StartProcessing() error {
	if !o.CanTransitionTo(OrderStatusProcessing) {
		return ErrInvalidTransition
	}

	o.status = OrderStatusProcessing
	o.updatedAt = time.Now()

	return nil
}

// Ship marks the order as shipped
func (o *Order) Ship(trackingNumber string) error {
	if !o.CanTransitionTo(OrderStatusShipped) {
		return ErrInvalidTransition
	}

	now := time.Now()
	o.status = OrderStatusShipped
	o.shippedAt = &now
	o.updatedAt = now

	o.AddEvent(OrderShippedEvent{
		OrderID:        o.id,
		TrackingNumber: trackingNumber,
		ShippedAt:      now,
	})

	return nil
}

// Deliver marks the order as delivered
func (o *Order) Deliver() error {
	if !o.CanTransitionTo(OrderStatusDelivered) {
		return ErrInvalidTransition
	}

	now := time.Now()
	o.status = OrderStatusDelivered
	o.deliveredAt = &now
	o.updatedAt = now

	o.AddEvent(OrderDeliveredEvent{
		OrderID:     o.id,
		DeliveredAt: now,
	})

	return nil
}

// Cancel cancels the order
func (o *Order) Cancel(reason string) error {
	if !o.CanTransitionTo(OrderStatusCancelled) {
		return ErrCannotCancelOrder
	}

	now := time.Now()
	o.status = OrderStatusCancelled
	o.cancelledAt = &now
	o.updatedAt = now

	o.AddEvent(OrderCancelledEvent{
		OrderID:     o.id,
		Reason:      reason,
		CancelledAt: now,
	})

	return nil
}

// Refund refunds the order
func (o *Order) Refund(reason string) error {
	if !o.CanTransitionTo(OrderStatusRefunded) {
		return ErrInvalidTransition
	}

	o.status = OrderStatusRefunded
	o.paymentStatus = PaymentStatusRefunded
	o.updatedAt = time.Now()

	o.AddEvent(OrderRefundedEvent{
		OrderID:    o.id,
		Reason:     reason,
		Amount:     o.total.Amount(),
		RefundedAt: o.updatedAt,
	})

	return nil
}

// ApplyDiscount applies a discount to the order
func (o *Order) ApplyDiscount(amount decimal.Decimal) {
	if o.status != OrderStatusPending {
		return
	}

	o.discount = Money{amount: amount, currency: "USD"}
	total := o.subtotal.Amount().Add(o.tax.Amount()).Add(o.shippingCost.Amount()).Sub(amount)
	if total.LessThan(decimal.Zero) {
		total = decimal.Zero
	}
	o.total = Money{amount: total, currency: "USD"}
	o.updatedAt = time.Now()
}

// SetBillingAddress sets the billing address
func (o *Order) SetBillingAddress(address *Address) {
	o.billingAddress = address
	o.updatedAt = time.Now()
}

// AddEvent adds a domain event
func (o *Order) AddEvent(event DomainEvent) {
	o.events = append(o.events, event)
}

// Events returns and clears domain events
func (o *Order) Events() []DomainEvent {
	events := o.events
	o.events = make([]DomainEvent, 0)
	return events
}

// generateOrderNumber generates a unique order number
func generateOrderNumber() string {
	return "ORD-" + time.Now().Format("20060102") + "-" + uuid.New().String()[:8]
}

// ============================================================
// VALUE OBJECTS
// ============================================================

// OrderItem represents an item in an order
type OrderItem struct {
	productID   uuid.UUID
	productName string
	sku         string
	quantity    int
	unitPrice   Money
	imageURL    string
}

// NewOrderItem creates a new order item
func NewOrderItem(productID uuid.UUID, name, sku string, quantity int, unitPrice decimal.Decimal, imageURL string) (OrderItem, error) {
	if quantity <= 0 {
		return OrderItem{}, ErrInvalidQuantity
	}

	return OrderItem{
		productID:   productID,
		productName: name,
		sku:         sku,
		quantity:    quantity,
		unitPrice:   Money{amount: unitPrice, currency: "USD"},
		imageURL:    imageURL,
	}, nil
}

func (i OrderItem) ProductID() uuid.UUID { return i.productID }
func (i OrderItem) ProductName() string  { return i.productName }
func (i OrderItem) SKU() string          { return i.sku }
func (i OrderItem) Quantity() int        { return i.quantity }
func (i OrderItem) UnitPrice() Money     { return i.unitPrice }
func (i OrderItem) ImageURL() string     { return i.imageURL }

func (i OrderItem) Total() Money {
	return Money{
		amount:   i.unitPrice.Amount().Mul(decimal.NewFromInt(int64(i.quantity))),
		currency: i.unitPrice.Currency(),
	}
}

// Money represents a monetary value
type Money struct {
	amount   decimal.Decimal
	currency string
}

func (m Money) Amount() decimal.Decimal { return m.amount }
func (m Money) Currency() string        { return m.currency }

// Address represents a shipping/billing address
type Address struct {
	firstName   string
	lastName    string
	company     string
	addressLine1 string
	addressLine2 string
	city        string
	state       string
	postalCode  string
	country     string
	phone       string
}

// NewAddress creates a new address
func NewAddress(firstName, lastName, line1, city, state, postalCode, country string) *Address {
	return &Address{
		firstName:    firstName,
		lastName:     lastName,
		addressLine1: line1,
		city:         city,
		state:        state,
		postalCode:   postalCode,
		country:      country,
	}
}

func (a *Address) FirstName() string    { return a.firstName }
func (a *Address) LastName() string     { return a.lastName }
func (a *Address) FullName() string     { return a.firstName + " " + a.lastName }
func (a *Address) Company() string      { return a.company }
func (a *Address) AddressLine1() string { return a.addressLine1 }
func (a *Address) AddressLine2() string { return a.addressLine2 }
func (a *Address) City() string         { return a.city }
func (a *Address) State() string        { return a.state }
func (a *Address) PostalCode() string   { return a.postalCode }
func (a *Address) Country() string      { return a.country }
func (a *Address) Phone() string        { return a.phone }

