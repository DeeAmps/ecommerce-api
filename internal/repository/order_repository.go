// Package repository - Order Repository
//
// Chapter 8: Order Processing
// ===========================
// Data access layer for orders

package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/yourusername/go-ecommerce/internal/models"
)

// OrderRepository handles order data access
type OrderRepository struct {
	db *pgxpool.Pool
}

// NewOrderRepository creates a new OrderRepository
func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create creates a new order
func (r *OrderRepository) Create(ctx context.Context, order *models.Order) error {
	query := `
		INSERT INTO orders (
			user_id, status, payment_status, subtotal, discount_amount,
			tax_amount, shipping_amount, total, currency,
			shipping_first_name, shipping_last_name, shipping_company,
			shipping_address_line1, shipping_address_line2, shipping_city,
			shipping_state, shipping_postal_code, shipping_country, shipping_phone,
			billing_first_name, billing_last_name, billing_company,
			billing_address_line1, billing_address_line2, billing_city,
			billing_state, billing_postal_code, billing_country, billing_phone,
			customer_notes
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15, $16, $17, $18, $19,
			$20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30
		) RETURNING id, order_number, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		order.UserID,
		order.Status,
		order.PaymentStatus,
		order.Subtotal,
		order.DiscountAmount,
		order.TaxAmount,
		order.ShippingAmount,
		order.Total,
		order.Currency,
		order.ShippingFirstName,
		order.ShippingLastName,
		order.ShippingCompany,
		order.ShippingAddressLine1,
		order.ShippingAddressLine2,
		order.ShippingCity,
		order.ShippingState,
		order.ShippingPostalCode,
		order.ShippingCountry,
		order.ShippingPhone,
		order.BillingFirstName,
		order.BillingLastName,
		order.BillingCompany,
		order.BillingAddressLine1,
		order.BillingAddressLine2,
		order.BillingCity,
		order.BillingState,
		order.BillingPostalCode,
		order.BillingCountry,
		order.BillingPhone,
		order.CustomerNotes,
	).Scan(&order.ID, &order.OrderNumber, &order.CreatedAt, &order.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	return nil
}

// CreateOrderItem creates an order item
func (r *OrderRepository) CreateOrderItem(ctx context.Context, item *models.OrderItem) error {
	query := `
		INSERT INTO order_items (
			order_id, product_id, product_name, product_sku,
			product_image_url, quantity, unit_price, total_price
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(ctx, query,
		item.OrderID,
		item.ProductID,
		item.ProductName,
		item.ProductSKU,
		item.ProductImageURL,
		item.Quantity,
		item.UnitPrice,
		item.TotalPrice,
	).Scan(&item.ID, &item.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create order item: %w", err)
	}

	return nil
}

// GetByID retrieves an order by ID
func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	query := `
		SELECT id, order_number, user_id, status, payment_status, payment_method,
			   payment_intent_id, subtotal, discount_amount, tax_amount,
			   shipping_amount, total, currency,
			   shipping_first_name, shipping_last_name, shipping_company,
			   shipping_address_line1, shipping_address_line2, shipping_city,
			   shipping_state, shipping_postal_code, shipping_country, shipping_phone,
			   billing_first_name, billing_last_name, billing_company,
			   billing_address_line1, billing_address_line2, billing_city,
			   billing_state, billing_postal_code, billing_country, billing_phone,
			   customer_notes, internal_notes, tracking_number, tracking_url,
			   paid_at, shipped_at, delivered_at, cancelled_at, created_at, updated_at
		FROM orders
		WHERE id = $1
	`

	order := &models.Order{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.OrderNumber,
		&order.UserID,
		&order.Status,
		&order.PaymentStatus,
		&order.PaymentMethod,
		&order.PaymentIntentID,
		&order.Subtotal,
		&order.DiscountAmount,
		&order.TaxAmount,
		&order.ShippingAmount,
		&order.Total,
		&order.Currency,
		&order.ShippingFirstName,
		&order.ShippingLastName,
		&order.ShippingCompany,
		&order.ShippingAddressLine1,
		&order.ShippingAddressLine2,
		&order.ShippingCity,
		&order.ShippingState,
		&order.ShippingPostalCode,
		&order.ShippingCountry,
		&order.ShippingPhone,
		&order.BillingFirstName,
		&order.BillingLastName,
		&order.BillingCompany,
		&order.BillingAddressLine1,
		&order.BillingAddressLine2,
		&order.BillingCity,
		&order.BillingState,
		&order.BillingPostalCode,
		&order.BillingCountry,
		&order.BillingPhone,
		&order.CustomerNotes,
		&order.InternalNotes,
		&order.TrackingNumber,
		&order.TrackingURL,
		&order.PaidAt,
		&order.ShippedAt,
		&order.DeliveredAt,
		&order.CancelledAt,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	// Load order items
	items, err := r.GetOrderItems(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	order.Items = items

	return order, nil
}

// GetByOrderNumber retrieves an order by order number
func (r *OrderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	query := `SELECT id FROM orders WHERE order_number = $1`
	
	var id uuid.UUID
	err := r.db.QueryRow(ctx, query, orderNumber).Scan(&id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order by number: %w", err)
	}

	return r.GetByID(ctx, id)
}

// GetByPaymentIntentID retrieves an order by Stripe payment intent ID
func (r *OrderRepository) GetByPaymentIntentID(ctx context.Context, paymentIntentID string) (*models.Order, error) {
	query := `SELECT id FROM orders WHERE payment_intent_id = $1`
	
	var id uuid.UUID
	err := r.db.QueryRow(ctx, query, paymentIntentID).Scan(&id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order by payment intent: %w", err)
	}

	return r.GetByID(ctx, id)
}

// GetOrderItems retrieves all items for an order
func (r *OrderRepository) GetOrderItems(ctx context.Context, orderID uuid.UUID) ([]models.OrderItem, error) {
	query := `
		SELECT id, order_id, product_id, product_name, product_sku,
			   product_image_url, quantity, unit_price, total_price, created_at
		FROM order_items
		WHERE order_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.ProductID,
			&item.ProductName,
			&item.ProductSKU,
			&item.ProductImageURL,
			&item.Quantity,
			&item.UnitPrice,
			&item.TotalPrice,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// UpdateStatus updates the order status
func (r *OrderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.OrderStatus) error {
	query := `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`

	result, err := r.db.Exec(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// UpdatePaymentStatus updates the payment status
func (r *OrderRepository) UpdatePaymentStatus(ctx context.Context, id uuid.UUID, status models.PaymentStatus) error {
	query := `UPDATE orders SET payment_status = $1, updated_at = NOW() WHERE id = $2`

	result, err := r.db.Exec(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// SetPaymentIntent sets the payment intent ID for an order
func (r *OrderRepository) SetPaymentIntent(ctx context.Context, id uuid.UUID, paymentIntentID string) error {
	query := `UPDATE orders SET payment_intent_id = $1, updated_at = NOW() WHERE id = $2`

	result, err := r.db.Exec(ctx, query, paymentIntentID, id)
	if err != nil {
		return fmt.Errorf("failed to set payment intent: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// MarkAsPaid marks the order as paid
func (r *OrderRepository) MarkAsPaid(ctx context.Context, id uuid.UUID, paymentMethod models.PaymentMethod) error {
	query := `
		UPDATE orders SET 
			status = $1,
			payment_status = $2,
			payment_method = $3,
			paid_at = NOW(),
			updated_at = NOW()
		WHERE id = $4
	`

	result, err := r.db.Exec(ctx, query, models.OrderStatusPaid, models.PaymentStatusSucceeded, paymentMethod, id)
	if err != nil {
		return fmt.Errorf("failed to mark order as paid: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// MarkAsShipped marks the order as shipped
func (r *OrderRepository) MarkAsShipped(ctx context.Context, id uuid.UUID, trackingNumber, trackingURL *string) error {
	query := `
		UPDATE orders SET 
			status = $1,
			tracking_number = $2,
			tracking_url = $3,
			shipped_at = NOW(),
			updated_at = NOW()
		WHERE id = $4
	`

	result, err := r.db.Exec(ctx, query, models.OrderStatusShipped, trackingNumber, trackingURL, id)
	if err != nil {
		return fmt.Errorf("failed to mark order as shipped: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// MarkAsDelivered marks the order as delivered
func (r *OrderRepository) MarkAsDelivered(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE orders SET 
			status = $1,
			delivered_at = NOW(),
			updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, models.OrderStatusDelivered, id)
	if err != nil {
		return fmt.Errorf("failed to mark order as delivered: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// Cancel cancels an order
func (r *OrderRepository) Cancel(ctx context.Context, id uuid.UUID, reason string) error {
	query := `
		UPDATE orders SET 
			status = $1,
			internal_notes = COALESCE(internal_notes, '') || $2,
			cancelled_at = NOW(),
			updated_at = NOW()
		WHERE id = $3
	`

	note := fmt.Sprintf("\n[%s] Cancelled: %s", time.Now().Format(time.RFC3339), reason)
	result, err := r.db.Exec(ctx, query, models.OrderStatusCancelled, note, id)
	if err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// List retrieves orders with filtering and pagination
func (r *OrderRepository) List(ctx context.Context, filter *models.OrderFilter, pagination *models.Pagination) ([]*models.Order, error) {
	baseQuery := `
		SELECT id, order_number, user_id, status, payment_status,
			   total, currency, created_at, updated_at
		FROM orders
	`

	countQuery := `SELECT COUNT(*) FROM orders`

	whereClause, args := r.buildWhereClause(filter)

	// Get total count
	err := r.db.QueryRow(ctx, countQuery+whereClause, args...).Scan(&pagination.Total)
	if err != nil {
		return nil, fmt.Errorf("failed to count orders: %w", err)
	}

	// Add pagination
	args = append(args, pagination.PageSize, pagination.Offset())
	fullQuery := baseQuery + whereClause + fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.db.Query(ctx, fullQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(
			&order.ID,
			&order.OrderNumber,
			&order.UserID,
			&order.Status,
			&order.PaymentStatus,
			&order.Total,
			&order.Currency,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, order)
	}

	return orders, nil
}

// GetUserOrders retrieves orders for a specific user
func (r *OrderRepository) GetUserOrders(ctx context.Context, userID uuid.UUID, pagination *models.Pagination) ([]*models.Order, error) {
	filter := &models.OrderFilter{UserID: &userID}
	return r.List(ctx, filter, pagination)
}

// buildWhereClause builds a dynamic WHERE clause
func (r *OrderRepository) buildWhereClause(filter *models.OrderFilter) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argNum := 1

	if filter == nil {
		return "", args
	}

	if filter.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argNum))
		args = append(args, *filter.UserID)
		argNum++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argNum))
		args = append(args, *filter.Status)
		argNum++
	}

	if filter.PaymentStatus != nil {
		conditions = append(conditions, fmt.Sprintf("payment_status = $%d", argNum))
		args = append(args, *filter.PaymentStatus)
		argNum++
	}

	if filter.DateFrom != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argNum))
		args = append(args, *filter.DateFrom)
		argNum++
	}

	if filter.DateTo != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argNum))
		args = append(args, *filter.DateTo)
		argNum++
	}

	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("order_number ILIKE $%d", argNum))
		args = append(args, "%"+filter.Search+"%")
		argNum++
	}

	if len(conditions) == 0 {
		return "", args
	}

	return " WHERE " + strings.Join(conditions, " AND "), args
}

// AddStatusHistory adds a status change to the order history
func (r *OrderRepository) AddStatusHistory(ctx context.Context, orderID uuid.UUID, status models.OrderStatus, notes *string, createdBy *uuid.UUID) error {
	query := `
		INSERT INTO order_status_history (order_id, status, notes, created_by)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.Exec(ctx, query, orderID, status, notes, createdBy)
	if err != nil {
		return fmt.Errorf("failed to add status history: %w", err)
	}

	return nil
}

// GetStatusHistory retrieves the status history for an order
func (r *OrderRepository) GetStatusHistory(ctx context.Context, orderID uuid.UUID) ([]models.OrderStatusChange, error) {
	query := `
		SELECT id, order_id, status, notes, created_by, created_at
		FROM order_status_history
		WHERE order_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get status history: %w", err)
	}
	defer rows.Close()

	var history []models.OrderStatusChange
	for rows.Next() {
		var h models.OrderStatusChange
		err := rows.Scan(
			&h.ID,
			&h.OrderID,
			&h.Status,
			&h.Notes,
			&h.CreatedBy,
			&h.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan status history: %w", err)
		}
		history = append(history, h)
	}

	return history, nil
}

// GetOrderStats retrieves order statistics
func (r *OrderRepository) GetOrderStats(ctx context.Context, userID *uuid.UUID) (*OrderStats, error) {
	var whereClause string
	var args []interface{}
	
	if userID != nil {
		whereClause = " WHERE user_id = $1"
		args = append(args, *userID)
	}

	query := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_orders,
			COALESCE(SUM(total), 0) as total_revenue,
			COUNT(*) FILTER (WHERE status = 'pending') as pending_orders,
			COUNT(*) FILTER (WHERE status = 'processing') as processing_orders,
			COUNT(*) FILTER (WHERE status = 'shipped') as shipped_orders,
			COUNT(*) FILTER (WHERE status = 'delivered') as delivered_orders
		FROM orders
		%s
	`, whereClause)

	stats := &OrderStats{}
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&stats.TotalOrders,
		&stats.TotalRevenue,
		&stats.PendingOrders,
		&stats.ProcessingOrders,
		&stats.ShippedOrders,
		&stats.DeliveredOrders,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get order stats: %w", err)
	}

	return stats, nil
}

// OrderStats holds order statistics
type OrderStats struct {
	TotalOrders       int64           `json:"total_orders"`
	TotalRevenue      decimal.Decimal `json:"total_revenue"`
	PendingOrders     int64           `json:"pending_orders"`
	ProcessingOrders  int64           `json:"processing_orders"`
	ShippedOrders     int64           `json:"shipped_orders"`
	DeliveredOrders   int64           `json:"delivered_orders"`
}

