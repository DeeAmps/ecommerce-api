// Package order - Order Domain Events
//
// Chapter 16: Domain-Driven Design
// ================================
// Domain events for the order aggregate

package order

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// DomainEvent interface for all domain events
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
	AggregateID() uuid.UUID
}

// OrderCreatedEvent is raised when an order is created
type OrderCreatedEvent struct {
	OrderID     uuid.UUID
	OrderNumber string
	UserID      uuid.UUID
	Total       decimal.Decimal
	CreatedAt   time.Time
}

func (e OrderCreatedEvent) EventName() string      { return "order.created" }
func (e OrderCreatedEvent) OccurredAt() time.Time  { return e.CreatedAt }
func (e OrderCreatedEvent) AggregateID() uuid.UUID { return e.OrderID }

// OrderConfirmedEvent is raised when an order is confirmed
type OrderConfirmedEvent struct {
	OrderID     uuid.UUID
	ConfirmedAt time.Time
}

func (e OrderConfirmedEvent) EventName() string      { return "order.confirmed" }
func (e OrderConfirmedEvent) OccurredAt() time.Time  { return e.ConfirmedAt }
func (e OrderConfirmedEvent) AggregateID() uuid.UUID { return e.OrderID }

// OrderPaidEvent is raised when an order is paid
type OrderPaidEvent struct {
	OrderID         uuid.UUID
	PaymentIntentID string
	Amount          decimal.Decimal
	PaidAt          time.Time
}

func (e OrderPaidEvent) EventName() string      { return "order.paid" }
func (e OrderPaidEvent) OccurredAt() time.Time  { return e.PaidAt }
func (e OrderPaidEvent) AggregateID() uuid.UUID { return e.OrderID }

// OrderShippedEvent is raised when an order is shipped
type OrderShippedEvent struct {
	OrderID        uuid.UUID
	TrackingNumber string
	ShippedAt      time.Time
}

func (e OrderShippedEvent) EventName() string      { return "order.shipped" }
func (e OrderShippedEvent) OccurredAt() time.Time  { return e.ShippedAt }
func (e OrderShippedEvent) AggregateID() uuid.UUID { return e.OrderID }

// OrderDeliveredEvent is raised when an order is delivered
type OrderDeliveredEvent struct {
	OrderID     uuid.UUID
	DeliveredAt time.Time
}

func (e OrderDeliveredEvent) EventName() string      { return "order.delivered" }
func (e OrderDeliveredEvent) OccurredAt() time.Time  { return e.DeliveredAt }
func (e OrderDeliveredEvent) AggregateID() uuid.UUID { return e.OrderID }

// OrderCancelledEvent is raised when an order is cancelled
type OrderCancelledEvent struct {
	OrderID     uuid.UUID
	Reason      string
	CancelledAt time.Time
}

func (e OrderCancelledEvent) EventName() string      { return "order.cancelled" }
func (e OrderCancelledEvent) OccurredAt() time.Time  { return e.CancelledAt }
func (e OrderCancelledEvent) AggregateID() uuid.UUID { return e.OrderID }

// OrderRefundedEvent is raised when an order is refunded
type OrderRefundedEvent struct {
	OrderID    uuid.UUID
	Reason     string
	Amount     decimal.Decimal
	RefundedAt time.Time
}

func (e OrderRefundedEvent) EventName() string      { return "order.refunded" }
func (e OrderRefundedEvent) OccurredAt() time.Time  { return e.RefundedAt }
func (e OrderRefundedEvent) AggregateID() uuid.UUID { return e.OrderID }

