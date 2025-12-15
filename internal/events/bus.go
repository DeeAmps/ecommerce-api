// Package events - Event Bus
//
// Chapter 18: Event-Driven Architecture
// =====================================
// Event bus for publish/subscribe patterns

package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Event represents a domain event
type Event struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	AggregateID string                 `json:"aggregate_id"`
	Payload     map[string]interface{} `json:"payload"`
	Metadata    map[string]string      `json:"metadata"`
	OccurredAt  time.Time              `json:"occurred_at"`
	Version     int                    `json:"version"`
}

// NewEvent creates a new event
func NewEvent(eventType, aggregateID string, payload map[string]interface{}) *Event {
	return &Event{
		ID:          uuid.New().String(),
		Type:        eventType,
		AggregateID: aggregateID,
		Payload:     payload,
		Metadata:    make(map[string]string),
		OccurredAt:  time.Now(),
		Version:     1,
	}
}

// Handler is a function that handles an event
type Handler func(ctx context.Context, event *Event) error

// EventBus provides pub/sub functionality
type EventBus struct {
	handlers map[string][]Handler
	mu       sync.RWMutex
	logger   *slog.Logger
}

// NewEventBus creates a new event bus
func NewEventBus(logger *slog.Logger) *EventBus {
	return &EventBus{
		handlers: make(map[string][]Handler),
		logger:   logger,
	}
}

// Subscribe registers a handler for an event type
func (eb *EventBus) Subscribe(eventType string, handler Handler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.handlers[eventType] = append(eb.handlers[eventType], handler)
	eb.logger.Info("Handler subscribed", "event_type", eventType)
}

// SubscribeAll registers a handler for all events
func (eb *EventBus) SubscribeAll(handler Handler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.handlers["*"] = append(eb.handlers["*"], handler)
	eb.logger.Info("Handler subscribed to all events")
}

// Publish publishes an event to all subscribed handlers
func (eb *EventBus) Publish(ctx context.Context, event *Event) error {
	eb.mu.RLock()
	defer eb.mu.RUnlock()

	eb.logger.Info("Publishing event",
		"event_id", event.ID,
		"event_type", event.Type,
		"aggregate_id", event.AggregateID,
	)

	// Get handlers for specific event type
	handlers := make([]Handler, 0)
	if h, ok := eb.handlers[event.Type]; ok {
		handlers = append(handlers, h...)
	}

	// Add wildcard handlers
	if h, ok := eb.handlers["*"]; ok {
		handlers = append(handlers, h...)
	}

	// Execute handlers
	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			eb.logger.Error("Handler failed",
				"event_id", event.ID,
				"event_type", event.Type,
				"error", err,
			)
			// Continue with other handlers
		}
	}

	return nil
}

// PublishAsync publishes an event asynchronously
func (eb *EventBus) PublishAsync(ctx context.Context, event *Event) {
	go func() {
		eb.Publish(ctx, event)
	}()
}

// ============================================================
// COMMON EVENT TYPES
// ============================================================

const (
	// User events
	EventTypeUserCreated         = "user.created"
	EventTypeUserUpdated         = "user.updated"
	EventTypeUserDeleted         = "user.deleted"
	EventTypeUserPasswordChanged = "user.password_changed"

	// Product events
	EventTypeProductCreated   = "product.created"
	EventTypeProductUpdated   = "product.updated"
	EventTypeProductDeleted   = "product.deleted"
	EventTypeProductPublished = "product.published"
	EventTypeLowStock         = "product.low_stock"
	EventTypeOutOfStock       = "product.out_of_stock"

	// Order events
	EventTypeOrderCreated   = "order.created"
	EventTypeOrderConfirmed = "order.confirmed"
	EventTypeOrderPaid      = "order.paid"
	EventTypeOrderShipped   = "order.shipped"
	EventTypeOrderDelivered = "order.delivered"
	EventTypeOrderCancelled = "order.cancelled"
	EventTypeOrderRefunded  = "order.refunded"

	// Payment events
	EventTypePaymentSucceeded = "payment.succeeded"
	EventTypePaymentFailed    = "payment.failed"
	EventTypeRefundCreated    = "refund.created"

	// Cart events
	EventTypeCartCreated   = "cart.created"
	EventTypeCartUpdated   = "cart.updated"
	EventTypeCartAbandoned = "cart.abandoned"
)

// ============================================================
// EVENT HELPERS
// ============================================================

// CreateUserCreatedEvent creates a user created event
func CreateUserCreatedEvent(userID, email string) *Event {
	return NewEvent(EventTypeUserCreated, userID, map[string]interface{}{
		"user_id": userID,
		"email":   email,
	})
}

// CreateOrderCreatedEvent creates an order created event
func CreateOrderCreatedEvent(orderID, userID string, total float64) *Event {
	return NewEvent(EventTypeOrderCreated, orderID, map[string]interface{}{
		"order_id": orderID,
		"user_id":  userID,
		"total":    total,
	})
}

// CreateOrderPaidEvent creates an order paid event
func CreateOrderPaidEvent(orderID, paymentIntentID string, amount float64) *Event {
	return NewEvent(EventTypeOrderPaid, orderID, map[string]interface{}{
		"order_id":          orderID,
		"payment_intent_id": paymentIntentID,
		"amount":            amount,
	})
}

// CreateLowStockEvent creates a low stock event
func CreateLowStockEvent(productID string, quantity int) *Event {
	return NewEvent(EventTypeLowStock, productID, map[string]interface{}{
		"product_id": productID,
		"quantity":   quantity,
	})
}

// ============================================================
// EVENT SERIALIZATION
// ============================================================

// ToJSON serializes an event to JSON
func (e *Event) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// FromJSON deserializes an event from JSON
func FromJSON(data []byte) (*Event, error) {
	var event Event
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event: %w", err)
	}
	return &event, nil
}

// WithMetadata adds metadata to an event
func (e *Event) WithMetadata(key, value string) *Event {
	e.Metadata[key] = value
	return e
}

// WithCorrelationID adds a correlation ID for tracing
func (e *Event) WithCorrelationID(correlationID string) *Event {
	e.Metadata["correlation_id"] = correlationID
	return e
}

// WithCausationID adds a causation ID (the event that caused this one)
func (e *Event) WithCausationID(causationID string) *Event {
	e.Metadata["causation_id"] = causationID
	return e
}

