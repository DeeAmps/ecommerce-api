// Package repository provides data access for the Order Service
//
// Chapter 23: Order Service
// ==========================
// Order repository implementation

package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

// Order represents an order entity
type Order struct {
	ID              string          `json:"id"`
	OrderNumber     string          `json:"order_number"`
	UserID          string          `json:"user_id"`
	Items           []OrderItem     `json:"items"`
	ShippingAddress Address         `json:"shipping_address"`
	BillingAddress  Address         `json:"billing_address"`
	Subtotal        decimal.Decimal `json:"subtotal"`
	Tax             decimal.Decimal `json:"tax"`
	ShippingCost    decimal.Decimal `json:"shipping_cost"`
	Discount        decimal.Decimal `json:"discount"`
	Total           decimal.Decimal `json:"total"`
	Status          string          `json:"status"`
	PaymentStatus   string          `json:"payment_status"`
	PaymentIntentID string          `json:"payment_intent_id"`
	Notes           string          `json:"notes"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	PaidAt          *time.Time      `json:"paid_at,omitempty"`
	ShippedAt       *time.Time      `json:"shipped_at,omitempty"`
	DeliveredAt     *time.Time      `json:"delivered_at,omitempty"`
	CancelledAt     *time.Time      `json:"cancelled_at,omitempty"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID   string          `json:"product_id"`
	ProductName string          `json:"product_name"`
	SKU         string          `json:"sku"`
	Quantity    int             `json:"quantity"`
	UnitPrice   decimal.Decimal `json:"unit_price"`
	Total       decimal.Decimal `json:"total"`
	ImageURL    string          `json:"image_url"`
}

// Address represents a shipping/billing address
type Address struct {
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Company      string `json:"company"`
	AddressLine1 string `json:"address_line1"`
	AddressLine2 string `json:"address_line2"`
	City         string `json:"city"`
	State        string `json:"state"`
	PostalCode   string `json:"postal_code"`
	Country      string `json:"country"`
	Phone        string `json:"phone"`
}

// OrderStatus constants
const (
	OrderStatusPending    = "pending"
	OrderStatusConfirmed  = "confirmed"
	OrderStatusProcessing = "processing"
	OrderStatusShipped    = "shipped"
	OrderStatusDelivered  = "delivered"
	OrderStatusCancelled  = "cancelled"
	OrderStatusRefunded   = "refunded"
)

// PaymentStatus constants
const (
	PaymentStatusPending   = "pending"
	PaymentStatusPaid      = "paid"
	PaymentStatusFailed    = "failed"
	PaymentStatusRefunded  = "refunded"
	PaymentStatusCancelled = "cancelled"
)

// OrderFilter represents filters for listing orders
type OrderFilter struct {
	UserID        string
	Status        string
	PaymentStatus string
	FromDate      *time.Time
	ToDate        *time.Time
	Page          int
	PageSize      int
}

// OrderRepository defines the order data access interface
type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	GetByID(ctx context.Context, id string) (*Order, error)
	GetByOrderNumber(ctx context.Context, orderNumber string) (*Order, error)
	Update(ctx context.Context, order *Order) error
	UpdateStatus(ctx context.Context, id string, status string) error
	UpdatePaymentStatus(ctx context.Context, id string, paymentStatus string, paymentIntentID string) error
	List(ctx context.Context, filter *OrderFilter) ([]*Order, int, error)
	ListByUser(ctx context.Context, userID string, filter *OrderFilter) ([]*Order, int, error)
}

// PostgresOrderRepository implements OrderRepository
type PostgresOrderRepository struct {
	db *sql.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *sql.DB) *PostgresOrderRepository {
	return &PostgresOrderRepository{db: db}
}

// GenerateOrderNumber generates a unique order number
func GenerateOrderNumber() string {
	timestamp := time.Now().Format("20060102")
	suffix := uuid.New().String()[:8]
	return fmt.Sprintf("ORD-%s-%s", timestamp, strings.ToUpper(suffix))
}

// Create creates a new order
func (r *PostgresOrderRepository) Create(ctx context.Context, order *Order) error {
	if order.ID == "" {
		order.ID = uuid.New().String()
	}
	if order.OrderNumber == "" {
		order.OrderNumber = GenerateOrderNumber()
	}
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	// Serialize addresses and items to JSON
	shippingAddrJSON, _ := json.Marshal(order.ShippingAddress)
	billingAddrJSON, _ := json.Marshal(order.BillingAddress)
	itemsJSON, _ := json.Marshal(order.Items)

	query := `
		INSERT INTO orders (
			id, order_number, user_id, items, shipping_address, billing_address,
			subtotal, tax, shipping_cost, discount, total, status, payment_status,
			payment_intent_id, notes, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`

	_, err := r.db.ExecContext(ctx, query,
		order.ID,
		order.OrderNumber,
		order.UserID,
		itemsJSON,
		shippingAddrJSON,
		billingAddrJSON,
		order.Subtotal,
		order.Tax,
		order.ShippingCost,
		order.Discount,
		order.Total,
		order.Status,
		order.PaymentStatus,
		order.PaymentIntentID,
		order.Notes,
		order.CreatedAt,
		order.UpdatedAt,
	)

	return err
}

// GetByID retrieves an order by ID
func (r *PostgresOrderRepository) GetByID(ctx context.Context, id string) (*Order, error) {
	return r.getByField(ctx, "id", id)
}

// GetByOrderNumber retrieves an order by order number
func (r *PostgresOrderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*Order, error) {
	return r.getByField(ctx, "order_number", orderNumber)
}

func (r *PostgresOrderRepository) getByField(ctx context.Context, field, value string) (*Order, error) {
	query := fmt.Sprintf(`
		SELECT id, order_number, user_id, items, shipping_address, billing_address,
			   subtotal, tax, shipping_cost, discount, total, status, payment_status,
			   payment_intent_id, notes, created_at, updated_at, paid_at, shipped_at,
			   delivered_at, cancelled_at
		FROM orders
		WHERE %s = $1
	`, field)

	order := &Order{}
	var itemsJSON, shippingAddrJSON, billingAddrJSON []byte

	err := r.db.QueryRowContext(ctx, query, value).Scan(
		&order.ID,
		&order.OrderNumber,
		&order.UserID,
		&itemsJSON,
		&shippingAddrJSON,
		&billingAddrJSON,
		&order.Subtotal,
		&order.Tax,
		&order.ShippingCost,
		&order.Discount,
		&order.Total,
		&order.Status,
		&order.PaymentStatus,
		&order.PaymentIntentID,
		&order.Notes,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.PaidAt,
		&order.ShippedAt,
		&order.DeliveredAt,
		&order.CancelledAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Deserialize JSON fields
	json.Unmarshal(itemsJSON, &order.Items)
	json.Unmarshal(shippingAddrJSON, &order.ShippingAddress)
	json.Unmarshal(billingAddrJSON, &order.BillingAddress)

	return order, nil
}

// Update updates an order
func (r *PostgresOrderRepository) Update(ctx context.Context, order *Order) error {
	order.UpdatedAt = time.Now()

	shippingAddrJSON, _ := json.Marshal(order.ShippingAddress)
	billingAddrJSON, _ := json.Marshal(order.BillingAddress)
	itemsJSON, _ := json.Marshal(order.Items)

	query := `
		UPDATE orders SET
			items = $2, shipping_address = $3, billing_address = $4,
			subtotal = $5, tax = $6, shipping_cost = $7, discount = $8, total = $9,
			status = $10, payment_status = $11, payment_intent_id = $12, notes = $13,
			updated_at = $14, paid_at = $15, shipped_at = $16, delivered_at = $17,
			cancelled_at = $18
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query,
		order.ID,
		itemsJSON,
		shippingAddrJSON,
		billingAddrJSON,
		order.Subtotal,
		order.Tax,
		order.ShippingCost,
		order.Discount,
		order.Total,
		order.Status,
		order.PaymentStatus,
		order.PaymentIntentID,
		order.Notes,
		order.UpdatedAt,
		order.PaidAt,
		order.ShippedAt,
		order.DeliveredAt,
		order.CancelledAt,
	)

	return err
}

// UpdateStatus updates order status
func (r *PostgresOrderRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	now := time.Now()
	var query string

	switch status {
	case OrderStatusShipped:
		query = "UPDATE orders SET status = $2, shipped_at = $3, updated_at = $3 WHERE id = $1"
	case OrderStatusDelivered:
		query = "UPDATE orders SET status = $2, delivered_at = $3, updated_at = $3 WHERE id = $1"
	case OrderStatusCancelled:
		query = "UPDATE orders SET status = $2, cancelled_at = $3, updated_at = $3 WHERE id = $1"
	default:
		query = "UPDATE orders SET status = $2, updated_at = $3 WHERE id = $1"
	}

	_, err := r.db.ExecContext(ctx, query, id, status, now)
	return err
}

// UpdatePaymentStatus updates payment status
func (r *PostgresOrderRepository) UpdatePaymentStatus(ctx context.Context, id string, paymentStatus string, paymentIntentID string) error {
	now := time.Now()
	var query string

	if paymentStatus == PaymentStatusPaid {
		query = "UPDATE orders SET payment_status = $2, payment_intent_id = $3, paid_at = $4, updated_at = $4 WHERE id = $1"
	} else {
		query = "UPDATE orders SET payment_status = $2, payment_intent_id = $3, updated_at = $4 WHERE id = $1"
	}

	_, err := r.db.ExecContext(ctx, query, id, paymentStatus, paymentIntentID, now)
	return err
}

// List lists orders with filters
func (r *PostgresOrderRepository) List(ctx context.Context, filter *OrderFilter) ([]*Order, int, error) {
	conditions := []string{"1 = 1"}
	args := []interface{}{}
	argNum := 1

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argNum))
		args = append(args, filter.Status)
		argNum++
	}

	if filter.PaymentStatus != "" {
		conditions = append(conditions, fmt.Sprintf("payment_status = $%d", argNum))
		args = append(args, filter.PaymentStatus)
		argNum++
	}

	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argNum))
		args = append(args, filter.FromDate)
		argNum++
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argNum))
		args = append(args, filter.ToDate)
		argNum++
	}

	return r.listWithConditions(ctx, conditions, args, argNum, filter.Page, filter.PageSize)
}

// ListByUser lists orders for a specific user
func (r *PostgresOrderRepository) ListByUser(ctx context.Context, userID string, filter *OrderFilter) ([]*Order, int, error) {
	conditions := []string{"user_id = $1"}
	args := []interface{}{userID}
	argNum := 2

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argNum))
		args = append(args, filter.Status)
		argNum++
	}

	return r.listWithConditions(ctx, conditions, args, argNum, filter.Page, filter.PageSize)
}

func (r *PostgresOrderRepository) listWithConditions(ctx context.Context, conditions []string, args []interface{}, argNum int, page, pageSize int) ([]*Order, int, error) {
	whereClause := strings.Join(conditions, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders WHERE %s", whereClause)
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Get page
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	args = append(args, pageSize, offset)

	query := fmt.Sprintf(`
		SELECT id, order_number, user_id, items, shipping_address, billing_address,
			   subtotal, tax, shipping_cost, discount, total, status, payment_status,
			   payment_intent_id, notes, created_at, updated_at, paid_at, shipped_at,
			   delivered_at, cancelled_at
		FROM orders
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argNum, argNum+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orders []*Order
	for rows.Next() {
		order := &Order{}
		var itemsJSON, shippingAddrJSON, billingAddrJSON []byte

		err := rows.Scan(
			&order.ID,
			&order.OrderNumber,
			&order.UserID,
			&itemsJSON,
			&shippingAddrJSON,
			&billingAddrJSON,
			&order.Subtotal,
			&order.Tax,
			&order.ShippingCost,
			&order.Discount,
			&order.Total,
			&order.Status,
			&order.PaymentStatus,
			&order.PaymentIntentID,
			&order.Notes,
			&order.CreatedAt,
			&order.UpdatedAt,
			&order.PaidAt,
			&order.ShippedAt,
			&order.DeliveredAt,
			&order.CancelledAt,
		)
		if err != nil {
			return nil, 0, err
		}

		json.Unmarshal(itemsJSON, &order.Items)
		json.Unmarshal(shippingAddrJSON, &order.ShippingAddress)
		json.Unmarshal(billingAddrJSON, &order.BillingAddress)

		orders = append(orders, order)
	}

	return orders, total, nil
}

// Ensure pq is used
var _ = pq.Array

