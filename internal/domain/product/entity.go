// Package product - Product Domain Entity
//
// Chapter 16: Domain-Driven Design
// ================================
// Product aggregate root and value objects

package product

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Domain errors
var (
	ErrInvalidProductName  = errors.New("product name cannot be empty")
	ErrInvalidPrice        = errors.New("price must be greater than zero")
	ErrInvalidSKU          = errors.New("SKU cannot be empty")
	ErrInsufficientStock   = errors.New("insufficient stock")
	ErrProductNotActive    = errors.New("product is not active")
	ErrNegativeQuantity    = errors.New("quantity cannot be negative")
)

// ProductStatus represents the status of a product
type ProductStatus string

const (
	ProductStatusDraft    ProductStatus = "draft"
	ProductStatusActive   ProductStatus = "active"
	ProductStatusArchived ProductStatus = "archived"
)

// Product is the aggregate root for the product domain
type Product struct {
	id               uuid.UUID
	name             string
	slug             string
	description      string
	shortDescription string
	sku              string
	price            Money
	compareAtPrice   *Money
	costPrice        *Money
	inventory        Inventory
	categoryID       *uuid.UUID
	dimensions       *Dimensions
	status           ProductStatus
	isFeatured       bool
	publishedAt      *time.Time
	createdAt        time.Time
	updatedAt        time.Time

	// Domain events
	events []DomainEvent
}

// NewProduct creates a new product with validation
func NewProduct(name, sku string, price decimal.Decimal) (*Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidProductName
	}

	sku = strings.TrimSpace(sku)
	if sku == "" {
		return nil, ErrInvalidSKU
	}

	m, err := NewMoney(price, "USD")
	if err != nil {
		return nil, err
	}

	now := time.Now()
	product := &Product{
		id:        uuid.New(),
		name:      name,
		slug:      generateSlug(name),
		sku:       sku,
		price:     m,
		inventory: NewInventory(0, true, false),
		status:    ProductStatusDraft,
		createdAt: now,
		updatedAt: now,
		events:    make([]DomainEvent, 0),
	}

	product.AddEvent(ProductCreatedEvent{
		ProductID: product.id,
		Name:      product.name,
		SKU:       product.sku,
		CreatedAt: now,
	})

	return product, nil
}

// Reconstitute creates a product from persisted data
func Reconstitute(
	id uuid.UUID,
	name, slug, description, shortDescription, sku string,
	price Money,
	compareAtPrice, costPrice *Money,
	inventory Inventory,
	categoryID *uuid.UUID,
	dimensions *Dimensions,
	status ProductStatus,
	isFeatured bool,
	publishedAt *time.Time,
	createdAt, updatedAt time.Time,
) *Product {
	return &Product{
		id:               id,
		name:             name,
		slug:             slug,
		description:      description,
		shortDescription: shortDescription,
		sku:              sku,
		price:            price,
		compareAtPrice:   compareAtPrice,
		costPrice:        costPrice,
		inventory:        inventory,
		categoryID:       categoryID,
		dimensions:       dimensions,
		status:           status,
		isFeatured:       isFeatured,
		publishedAt:      publishedAt,
		createdAt:        createdAt,
		updatedAt:        updatedAt,
		events:           make([]DomainEvent, 0),
	}
}

// Getters
func (p *Product) ID() uuid.UUID             { return p.id }
func (p *Product) Name() string              { return p.name }
func (p *Product) Slug() string              { return p.slug }
func (p *Product) Description() string       { return p.description }
func (p *Product) ShortDescription() string  { return p.shortDescription }
func (p *Product) SKU() string               { return p.sku }
func (p *Product) Price() Money              { return p.price }
func (p *Product) CompareAtPrice() *Money    { return p.compareAtPrice }
func (p *Product) CostPrice() *Money         { return p.costPrice }
func (p *Product) Inventory() Inventory      { return p.inventory }
func (p *Product) CategoryID() *uuid.UUID    { return p.categoryID }
func (p *Product) Dimensions() *Dimensions   { return p.dimensions }
func (p *Product) Status() ProductStatus     { return p.status }
func (p *Product) IsFeatured() bool          { return p.isFeatured }
func (p *Product) PublishedAt() *time.Time   { return p.publishedAt }
func (p *Product) CreatedAt() time.Time      { return p.createdAt }
func (p *Product) UpdatedAt() time.Time      { return p.updatedAt }

// IsActive checks if product is available for sale
func (p *Product) IsActive() bool {
	return p.status == ProductStatusActive
}

// IsInStock checks if product is in stock
func (p *Product) IsInStock() bool {
	return p.inventory.IsInStock()
}

// HasDiscount checks if product has a discount
func (p *Product) HasDiscount() bool {
	if p.compareAtPrice == nil {
		return false
	}
	return p.compareAtPrice.Amount().GreaterThan(p.price.Amount())
}

// DiscountPercentage calculates discount percentage
func (p *Product) DiscountPercentage() int {
	if !p.HasDiscount() {
		return 0
	}
	diff := p.compareAtPrice.Amount().Sub(p.price.Amount())
	percentage := diff.Div(p.compareAtPrice.Amount()).Mul(decimal.NewFromInt(100))
	return int(percentage.IntPart())
}

// UpdateDetails updates product details
func (p *Product) UpdateDetails(name, description, shortDescription string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrInvalidProductName
	}

	p.name = name
	p.slug = generateSlug(name)
	p.description = description
	p.shortDescription = shortDescription
	p.updatedAt = time.Now()

	return nil
}

// UpdatePrice updates the product price
func (p *Product) UpdatePrice(newPrice decimal.Decimal) error {
	m, err := NewMoney(newPrice, p.price.Currency())
	if err != nil {
		return err
	}

	oldPrice := p.price
	p.price = m
	p.updatedAt = time.Now()

	p.AddEvent(PriceChangedEvent{
		ProductID: p.id,
		OldPrice:  oldPrice.Amount(),
		NewPrice:  m.Amount(),
		ChangedAt: p.updatedAt,
	})

	return nil
}

// SetCompareAtPrice sets the compare-at price (for discounts)
func (p *Product) SetCompareAtPrice(price *decimal.Decimal) error {
	if price == nil {
		p.compareAtPrice = nil
		return nil
	}

	m, err := NewMoney(*price, p.price.Currency())
	if err != nil {
		return err
	}
	p.compareAtPrice = &m
	p.updatedAt = time.Now()
	return nil
}

// AddStock adds stock to inventory
func (p *Product) AddStock(quantity int) error {
	if quantity < 0 {
		return ErrNegativeQuantity
	}

	oldQty := p.inventory.Quantity()
	p.inventory = p.inventory.Add(quantity)
	p.updatedAt = time.Now()

	p.AddEvent(StockAddedEvent{
		ProductID:   p.id,
		OldQuantity: oldQty,
		NewQuantity: p.inventory.Quantity(),
		AddedAt:     p.updatedAt,
	})

	return nil
}

// RemoveStock removes stock from inventory
func (p *Product) RemoveStock(quantity int) error {
	if quantity < 0 {
		return ErrNegativeQuantity
	}

	if !p.inventory.CanFulfill(quantity) {
		return ErrInsufficientStock
	}

	oldQty := p.inventory.Quantity()
	p.inventory = p.inventory.Remove(quantity)
	p.updatedAt = time.Now()

	p.AddEvent(StockRemovedEvent{
		ProductID:   p.id,
		OldQuantity: oldQty,
		NewQuantity: p.inventory.Quantity(),
		RemovedAt:   p.updatedAt,
	})

	// Check for low stock
	if p.inventory.IsLowStock() {
		p.AddEvent(LowStockEvent{
			ProductID: p.id,
			Quantity:  p.inventory.Quantity(),
			AlertedAt: p.updatedAt,
		})
	}

	return nil
}

// ReserveStock reserves stock for an order
func (p *Product) ReserveStock(quantity int) error {
	if !p.IsActive() {
		return ErrProductNotActive
	}

	if !p.inventory.CanFulfill(quantity) {
		return ErrInsufficientStock
	}

	return nil
}

// Publish makes the product active and available for sale
func (p *Product) Publish() {
	now := time.Now()
	p.status = ProductStatusActive
	p.publishedAt = &now
	p.updatedAt = now

	p.AddEvent(ProductPublishedEvent{
		ProductID:   p.id,
		PublishedAt: now,
	})
}

// Archive archives the product
func (p *Product) Archive() {
	p.status = ProductStatusArchived
	p.updatedAt = time.Now()

	p.AddEvent(ProductArchivedEvent{
		ProductID:  p.id,
		ArchivedAt: p.updatedAt,
	})
}

// SetCategory sets the product category
func (p *Product) SetCategory(categoryID *uuid.UUID) {
	p.categoryID = categoryID
	p.updatedAt = time.Now()
}

// SetDimensions sets product dimensions
func (p *Product) SetDimensions(weight, length, width, height decimal.Decimal) {
	p.dimensions = &Dimensions{
		weight: weight,
		length: length,
		width:  width,
		height: height,
	}
	p.updatedAt = time.Now()
}

// AddEvent adds a domain event
func (p *Product) AddEvent(event DomainEvent) {
	p.events = append(p.events, event)
}

// Events returns and clears domain events
func (p *Product) Events() []DomainEvent {
	events := p.events
	p.events = make([]DomainEvent, 0)
	return events
}

// generateSlug creates a URL-safe slug from name
func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove non-alphanumeric characters except hyphens
	var result strings.Builder
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// ============================================================
// VALUE OBJECTS
// ============================================================

// Money represents a monetary value
type Money struct {
	amount   decimal.Decimal
	currency string
}

// NewMoney creates a new Money value object
func NewMoney(amount decimal.Decimal, currency string) (Money, error) {
	if amount.LessThan(decimal.Zero) {
		return Money{}, ErrInvalidPrice
	}
	if currency == "" {
		currency = "USD"
	}
	return Money{amount: amount, currency: currency}, nil
}

func (m Money) Amount() decimal.Decimal { return m.amount }
func (m Money) Currency() string        { return m.currency }

func (m Money) Add(other Money) Money {
	return Money{amount: m.amount.Add(other.amount), currency: m.currency}
}

func (m Money) Multiply(quantity int) Money {
	return Money{amount: m.amount.Mul(decimal.NewFromInt(int64(quantity))), currency: m.currency}
}

// Inventory represents product inventory
type Inventory struct {
	quantity       int
	trackInventory bool
	allowBackorder bool
	lowStockThreshold int
}

// NewInventory creates a new Inventory value object
func NewInventory(quantity int, trackInventory, allowBackorder bool) Inventory {
	return Inventory{
		quantity:          quantity,
		trackInventory:    trackInventory,
		allowBackorder:    allowBackorder,
		lowStockThreshold: 10, // Default
	}
}

func (i Inventory) Quantity() int       { return i.quantity }
func (i Inventory) TrackInventory() bool { return i.trackInventory }
func (i Inventory) AllowBackorder() bool { return i.allowBackorder }

func (i Inventory) IsInStock() bool {
	if !i.trackInventory {
		return true
	}
	return i.quantity > 0 || i.allowBackorder
}

func (i Inventory) IsLowStock() bool {
	return i.trackInventory && i.quantity <= i.lowStockThreshold
}

func (i Inventory) CanFulfill(quantity int) bool {
	if !i.trackInventory {
		return true
	}
	return i.quantity >= quantity || i.allowBackorder
}

func (i Inventory) Add(quantity int) Inventory {
	return Inventory{
		quantity:          i.quantity + quantity,
		trackInventory:    i.trackInventory,
		allowBackorder:    i.allowBackorder,
		lowStockThreshold: i.lowStockThreshold,
	}
}

func (i Inventory) Remove(quantity int) Inventory {
	newQty := i.quantity - quantity
	if newQty < 0 {
		newQty = 0
	}
	return Inventory{
		quantity:          newQty,
		trackInventory:    i.trackInventory,
		allowBackorder:    i.allowBackorder,
		lowStockThreshold: i.lowStockThreshold,
	}
}

// Dimensions represents product dimensions
type Dimensions struct {
	weight decimal.Decimal
	length decimal.Decimal
	width  decimal.Decimal
	height decimal.Decimal
}

func (d Dimensions) Weight() decimal.Decimal { return d.weight }
func (d Dimensions) Length() decimal.Decimal { return d.length }
func (d Dimensions) Width() decimal.Decimal  { return d.width }
func (d Dimensions) Height() decimal.Decimal { return d.height }

func (d Dimensions) Volume() decimal.Decimal {
	return d.length.Mul(d.width).Mul(d.height)
}

