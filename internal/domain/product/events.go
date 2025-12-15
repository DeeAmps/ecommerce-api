// Package product - Product Domain Events
//
// Chapter 16: Domain-Driven Design
// ================================
// Domain events for the product aggregate

package product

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

// ProductCreatedEvent is raised when a product is created
type ProductCreatedEvent struct {
	ProductID uuid.UUID
	Name      string
	SKU       string
	CreatedAt time.Time
}

func (e ProductCreatedEvent) EventName() string      { return "product.created" }
func (e ProductCreatedEvent) OccurredAt() time.Time  { return e.CreatedAt }
func (e ProductCreatedEvent) AggregateID() uuid.UUID { return e.ProductID }

// ProductPublishedEvent is raised when a product is published
type ProductPublishedEvent struct {
	ProductID   uuid.UUID
	PublishedAt time.Time
}

func (e ProductPublishedEvent) EventName() string      { return "product.published" }
func (e ProductPublishedEvent) OccurredAt() time.Time  { return e.PublishedAt }
func (e ProductPublishedEvent) AggregateID() uuid.UUID { return e.ProductID }

// ProductArchivedEvent is raised when a product is archived
type ProductArchivedEvent struct {
	ProductID  uuid.UUID
	ArchivedAt time.Time
}

func (e ProductArchivedEvent) EventName() string      { return "product.archived" }
func (e ProductArchivedEvent) OccurredAt() time.Time  { return e.ArchivedAt }
func (e ProductArchivedEvent) AggregateID() uuid.UUID { return e.ProductID }

// PriceChangedEvent is raised when product price changes
type PriceChangedEvent struct {
	ProductID uuid.UUID
	OldPrice  decimal.Decimal
	NewPrice  decimal.Decimal
	ChangedAt time.Time
}

func (e PriceChangedEvent) EventName() string      { return "product.price_changed" }
func (e PriceChangedEvent) OccurredAt() time.Time  { return e.ChangedAt }
func (e PriceChangedEvent) AggregateID() uuid.UUID { return e.ProductID }

// StockAddedEvent is raised when stock is added
type StockAddedEvent struct {
	ProductID   uuid.UUID
	OldQuantity int
	NewQuantity int
	AddedAt     time.Time
}

func (e StockAddedEvent) EventName() string      { return "product.stock_added" }
func (e StockAddedEvent) OccurredAt() time.Time  { return e.AddedAt }
func (e StockAddedEvent) AggregateID() uuid.UUID { return e.ProductID }

// StockRemovedEvent is raised when stock is removed
type StockRemovedEvent struct {
	ProductID   uuid.UUID
	OldQuantity int
	NewQuantity int
	RemovedAt   time.Time
}

func (e StockRemovedEvent) EventName() string      { return "product.stock_removed" }
func (e StockRemovedEvent) OccurredAt() time.Time  { return e.RemovedAt }
func (e StockRemovedEvent) AggregateID() uuid.UUID { return e.ProductID }

// LowStockEvent is raised when stock falls below threshold
type LowStockEvent struct {
	ProductID uuid.UUID
	Quantity  int
	AlertedAt time.Time
}

func (e LowStockEvent) EventName() string      { return "product.low_stock" }
func (e LowStockEvent) OccurredAt() time.Time  { return e.AlertedAt }
func (e LowStockEvent) AggregateID() uuid.UUID { return e.ProductID }

// OutOfStockEvent is raised when product goes out of stock
type OutOfStockEvent struct {
	ProductID uuid.UUID
	OutAt     time.Time
}

func (e OutOfStockEvent) EventName() string      { return "product.out_of_stock" }
func (e OutOfStockEvent) OccurredAt() time.Time  { return e.OutAt }
func (e OutOfStockEvent) AggregateID() uuid.UUID { return e.ProductID }

