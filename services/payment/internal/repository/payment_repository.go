// Package repository provides data access for the Payment Service
//
// Chapter 24: Payment Service
// ============================
// Payment repository with PCI compliance considerations

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// PaymentIntent represents a payment intent (pre-authorization)
type PaymentIntent struct {
	ID               string          `json:"id"`
	OrderID          string          `json:"order_id"`
	CustomerID       string          `json:"customer_id"`
	Amount           decimal.Decimal `json:"amount"`
	Currency         string          `json:"currency"`
	Status           string          `json:"status"`
	PaymentMethod    string          `json:"payment_method"`
	Provider         string          `json:"provider"` // stripe, paypal
	ProviderIntentID string          `json:"provider_intent_id"`
	ClientSecret     string          `json:"client_secret"`
	Metadata         map[string]string `json:"metadata"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	ExpiresAt        *time.Time      `json:"expires_at"`
}

// Payment represents a completed payment
type Payment struct {
	ID                string          `json:"id"`
	PaymentIntentID   string          `json:"payment_intent_id"`
	OrderID           string          `json:"order_id"`
	CustomerID        string          `json:"customer_id"`
	Amount            decimal.Decimal `json:"amount"`
	Currency          string          `json:"currency"`
	Status            string          `json:"status"`
	PaymentMethod     string          `json:"payment_method"`
	Provider          string          `json:"provider"`
	ProviderPaymentID string          `json:"provider_payment_id"`
	// PCI Compliance: Never store full card numbers
	Last4           string    `json:"last4"`
	CardBrand       string    `json:"card_brand"`
	ProcessedAt     time.Time `json:"processed_at"`
	CreatedAt       time.Time `json:"created_at"`
}

// Refund represents a payment refund
type Refund struct {
	ID               string          `json:"id"`
	PaymentID        string          `json:"payment_id"`
	Amount           decimal.Decimal `json:"amount"`
	Currency         string          `json:"currency"`
	Status           string          `json:"status"`
	Reason           string          `json:"reason"`
	Provider         string          `json:"provider"`
	ProviderRefundID string          `json:"provider_refund_id"`
	CreatedAt        time.Time       `json:"created_at"`
	ProcessedAt      *time.Time      `json:"processed_at"`
}

// PaymentIntentStatus constants
const (
	PaymentIntentStatusCreated            = "created"
	PaymentIntentStatusRequiresPayment    = "requires_payment_method"
	PaymentIntentStatusRequiresConfirm    = "requires_confirmation"
	PaymentIntentStatusRequiresAction     = "requires_action"
	PaymentIntentStatusProcessing         = "processing"
	PaymentIntentStatusSucceeded          = "succeeded"
	PaymentIntentStatusCanceled           = "canceled"
)

// PaymentStatus constants
const (
	PaymentStatusPending   = "pending"
	PaymentStatusSucceeded = "succeeded"
	PaymentStatusFailed    = "failed"
	PaymentStatusRefunded  = "refunded"
)

// RefundStatus constants
const (
	RefundStatusPending   = "pending"
	RefundStatusSucceeded = "succeeded"
	RefundStatusFailed    = "failed"
)

// PaymentFilter for listing payments
type PaymentFilter struct {
	OrderID    string
	CustomerID string
	Status     string
	Provider   string
	FromDate   *time.Time
	ToDate     *time.Time
	Page       int
	PageSize   int
}

// PaymentRepository defines the payment data access interface
type PaymentRepository interface {
	// Payment Intents
	CreatePaymentIntent(ctx context.Context, intent *PaymentIntent) error
	GetPaymentIntent(ctx context.Context, id string) (*PaymentIntent, error)
	GetPaymentIntentByProviderID(ctx context.Context, providerID string) (*PaymentIntent, error)
	UpdatePaymentIntent(ctx context.Context, intent *PaymentIntent) error

	// Payments
	CreatePayment(ctx context.Context, payment *Payment) error
	GetPayment(ctx context.Context, id string) (*Payment, error)
	GetPaymentByIntentID(ctx context.Context, intentID string) (*Payment, error)
	ListPayments(ctx context.Context, filter *PaymentFilter) ([]*Payment, int, error)

	// Refunds
	CreateRefund(ctx context.Context, refund *Refund) error
	GetRefund(ctx context.Context, id string) (*Refund, error)
	UpdateRefund(ctx context.Context, refund *Refund) error
	ListRefunds(ctx context.Context, paymentID string) ([]*Refund, error)

	// Idempotency
	GetIdempotencyKey(ctx context.Context, key string) (string, error)
	SetIdempotencyKey(ctx context.Context, key, value string, ttl time.Duration) error
}

// PostgresPaymentRepository implements PaymentRepository
type PostgresPaymentRepository struct {
	db *sql.DB
}

// NewPaymentRepository creates a new payment repository
func NewPaymentRepository(db *sql.DB) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{db: db}
}

// CreatePaymentIntent creates a new payment intent
func (r *PostgresPaymentRepository) CreatePaymentIntent(ctx context.Context, intent *PaymentIntent) error {
	if intent.ID == "" {
		intent.ID = "pi_" + uuid.New().String()
	}
	intent.CreatedAt = time.Now()
	intent.UpdatedAt = time.Now()

	query := `
		INSERT INTO payment_intents (
			id, order_id, customer_id, amount, currency, status,
			payment_method, provider, provider_intent_id, client_secret,
			created_at, updated_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	_, err := r.db.ExecContext(ctx, query,
		intent.ID,
		intent.OrderID,
		intent.CustomerID,
		intent.Amount,
		intent.Currency,
		intent.Status,
		intent.PaymentMethod,
		intent.Provider,
		intent.ProviderIntentID,
		intent.ClientSecret,
		intent.CreatedAt,
		intent.UpdatedAt,
		intent.ExpiresAt,
	)

	return err
}

// GetPaymentIntent retrieves a payment intent by ID
func (r *PostgresPaymentRepository) GetPaymentIntent(ctx context.Context, id string) (*PaymentIntent, error) {
	query := `
		SELECT id, order_id, customer_id, amount, currency, status,
			   payment_method, provider, provider_intent_id, client_secret,
			   created_at, updated_at, expires_at
		FROM payment_intents
		WHERE id = $1
	`

	intent := &PaymentIntent{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&intent.ID,
		&intent.OrderID,
		&intent.CustomerID,
		&intent.Amount,
		&intent.Currency,
		&intent.Status,
		&intent.PaymentMethod,
		&intent.Provider,
		&intent.ProviderIntentID,
		&intent.ClientSecret,
		&intent.CreatedAt,
		&intent.UpdatedAt,
		&intent.ExpiresAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return intent, err
}

// GetPaymentIntentByProviderID retrieves a payment intent by provider ID
func (r *PostgresPaymentRepository) GetPaymentIntentByProviderID(ctx context.Context, providerID string) (*PaymentIntent, error) {
	query := `
		SELECT id, order_id, customer_id, amount, currency, status,
			   payment_method, provider, provider_intent_id, client_secret,
			   created_at, updated_at, expires_at
		FROM payment_intents
		WHERE provider_intent_id = $1
	`

	intent := &PaymentIntent{}
	err := r.db.QueryRowContext(ctx, query, providerID).Scan(
		&intent.ID,
		&intent.OrderID,
		&intent.CustomerID,
		&intent.Amount,
		&intent.Currency,
		&intent.Status,
		&intent.PaymentMethod,
		&intent.Provider,
		&intent.ProviderIntentID,
		&intent.ClientSecret,
		&intent.CreatedAt,
		&intent.UpdatedAt,
		&intent.ExpiresAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return intent, err
}

// UpdatePaymentIntent updates a payment intent
func (r *PostgresPaymentRepository) UpdatePaymentIntent(ctx context.Context, intent *PaymentIntent) error {
	intent.UpdatedAt = time.Now()

	query := `
		UPDATE payment_intents SET
			status = $2, payment_method = $3, provider_intent_id = $4,
			client_secret = $5, updated_at = $6
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query,
		intent.ID,
		intent.Status,
		intent.PaymentMethod,
		intent.ProviderIntentID,
		intent.ClientSecret,
		intent.UpdatedAt,
	)

	return err
}

// CreatePayment creates a new payment record
func (r *PostgresPaymentRepository) CreatePayment(ctx context.Context, payment *Payment) error {
	if payment.ID == "" {
		payment.ID = "pay_" + uuid.New().String()
	}
	payment.CreatedAt = time.Now()

	query := `
		INSERT INTO payments (
			id, payment_intent_id, order_id, customer_id, amount, currency,
			status, payment_method, provider, provider_payment_id,
			last4, card_brand, processed_at, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err := r.db.ExecContext(ctx, query,
		payment.ID,
		payment.PaymentIntentID,
		payment.OrderID,
		payment.CustomerID,
		payment.Amount,
		payment.Currency,
		payment.Status,
		payment.PaymentMethod,
		payment.Provider,
		payment.ProviderPaymentID,
		payment.Last4,
		payment.CardBrand,
		payment.ProcessedAt,
		payment.CreatedAt,
	)

	return err
}

// GetPayment retrieves a payment by ID
func (r *PostgresPaymentRepository) GetPayment(ctx context.Context, id string) (*Payment, error) {
	query := `
		SELECT id, payment_intent_id, order_id, customer_id, amount, currency,
			   status, payment_method, provider, provider_payment_id,
			   last4, card_brand, processed_at, created_at
		FROM payments
		WHERE id = $1
	`

	payment := &Payment{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&payment.ID,
		&payment.PaymentIntentID,
		&payment.OrderID,
		&payment.CustomerID,
		&payment.Amount,
		&payment.Currency,
		&payment.Status,
		&payment.PaymentMethod,
		&payment.Provider,
		&payment.ProviderPaymentID,
		&payment.Last4,
		&payment.CardBrand,
		&payment.ProcessedAt,
		&payment.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return payment, err
}

// GetPaymentByIntentID retrieves a payment by intent ID
func (r *PostgresPaymentRepository) GetPaymentByIntentID(ctx context.Context, intentID string) (*Payment, error) {
	query := `
		SELECT id, payment_intent_id, order_id, customer_id, amount, currency,
			   status, payment_method, provider, provider_payment_id,
			   last4, card_brand, processed_at, created_at
		FROM payments
		WHERE payment_intent_id = $1
	`

	payment := &Payment{}
	err := r.db.QueryRowContext(ctx, query, intentID).Scan(
		&payment.ID,
		&payment.PaymentIntentID,
		&payment.OrderID,
		&payment.CustomerID,
		&payment.Amount,
		&payment.Currency,
		&payment.Status,
		&payment.PaymentMethod,
		&payment.Provider,
		&payment.ProviderPaymentID,
		&payment.Last4,
		&payment.CardBrand,
		&payment.ProcessedAt,
		&payment.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return payment, err
}

// ListPayments lists payments with filters
func (r *PostgresPaymentRepository) ListPayments(ctx context.Context, filter *PaymentFilter) ([]*Payment, int, error) {
	conditions := []string{"1 = 1"}
	args := []interface{}{}
	argNum := 1

	if filter.OrderID != "" {
		conditions = append(conditions, fmt.Sprintf("order_id = $%d", argNum))
		args = append(args, filter.OrderID)
		argNum++
	}

	if filter.CustomerID != "" {
		conditions = append(conditions, fmt.Sprintf("customer_id = $%d", argNum))
		args = append(args, filter.CustomerID)
		argNum++
	}

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argNum))
		args = append(args, filter.Status)
		argNum++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM payments WHERE %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Paginate
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}

	offset := (filter.Page - 1) * filter.PageSize
	args = append(args, filter.PageSize, offset)

	query := fmt.Sprintf(`
		SELECT id, payment_intent_id, order_id, customer_id, amount, currency,
			   status, payment_method, provider, provider_payment_id,
			   last4, card_brand, processed_at, created_at
		FROM payments
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argNum, argNum+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []*Payment
	for rows.Next() {
		payment := &Payment{}
		err := rows.Scan(
			&payment.ID,
			&payment.PaymentIntentID,
			&payment.OrderID,
			&payment.CustomerID,
			&payment.Amount,
			&payment.Currency,
			&payment.Status,
			&payment.PaymentMethod,
			&payment.Provider,
			&payment.ProviderPaymentID,
			&payment.Last4,
			&payment.CardBrand,
			&payment.ProcessedAt,
			&payment.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		payments = append(payments, payment)
	}

	return payments, total, nil
}

// CreateRefund creates a new refund
func (r *PostgresPaymentRepository) CreateRefund(ctx context.Context, refund *Refund) error {
	if refund.ID == "" {
		refund.ID = "ref_" + uuid.New().String()
	}
	refund.CreatedAt = time.Now()

	query := `
		INSERT INTO refunds (
			id, payment_id, amount, currency, status, reason,
			provider, provider_refund_id, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.db.ExecContext(ctx, query,
		refund.ID,
		refund.PaymentID,
		refund.Amount,
		refund.Currency,
		refund.Status,
		refund.Reason,
		refund.Provider,
		refund.ProviderRefundID,
		refund.CreatedAt,
	)

	return err
}

// GetRefund retrieves a refund by ID
func (r *PostgresPaymentRepository) GetRefund(ctx context.Context, id string) (*Refund, error) {
	query := `
		SELECT id, payment_id, amount, currency, status, reason,
			   provider, provider_refund_id, created_at, processed_at
		FROM refunds
		WHERE id = $1
	`

	refund := &Refund{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&refund.ID,
		&refund.PaymentID,
		&refund.Amount,
		&refund.Currency,
		&refund.Status,
		&refund.Reason,
		&refund.Provider,
		&refund.ProviderRefundID,
		&refund.CreatedAt,
		&refund.ProcessedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return refund, err
}

// UpdateRefund updates a refund
func (r *PostgresPaymentRepository) UpdateRefund(ctx context.Context, refund *Refund) error {
	query := `
		UPDATE refunds SET
			status = $2, provider_refund_id = $3, processed_at = $4
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query,
		refund.ID,
		refund.Status,
		refund.ProviderRefundID,
		refund.ProcessedAt,
	)

	return err
}

// ListRefunds lists refunds for a payment
func (r *PostgresPaymentRepository) ListRefunds(ctx context.Context, paymentID string) ([]*Refund, error) {
	query := `
		SELECT id, payment_id, amount, currency, status, reason,
			   provider, provider_refund_id, created_at, processed_at
		FROM refunds
		WHERE payment_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, paymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refunds []*Refund
	for rows.Next() {
		refund := &Refund{}
		err := rows.Scan(
			&refund.ID,
			&refund.PaymentID,
			&refund.Amount,
			&refund.Currency,
			&refund.Status,
			&refund.Reason,
			&refund.Provider,
			&refund.ProviderRefundID,
			&refund.CreatedAt,
			&refund.ProcessedAt,
		)
		if err != nil {
			return nil, err
		}
		refunds = append(refunds, refund)
	}

	return refunds, nil
}

// GetIdempotencyKey retrieves an idempotency key value
func (r *PostgresPaymentRepository) GetIdempotencyKey(ctx context.Context, key string) (string, error) {
	var value string
	err := r.db.QueryRowContext(ctx,
		"SELECT value FROM idempotency_keys WHERE key = $1 AND expires_at > NOW()",
		key,
	).Scan(&value)

	if err == sql.ErrNoRows {
		return "", nil
	}

	return value, err
}

// SetIdempotencyKey sets an idempotency key
func (r *PostgresPaymentRepository) SetIdempotencyKey(ctx context.Context, key, value string, ttl time.Duration) error {
	expiresAt := time.Now().Add(ttl)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO idempotency_keys (key, value, expires_at) VALUES ($1, $2, $3)
		 ON CONFLICT (key) DO UPDATE SET value = $2, expires_at = $3`,
		key, value, expiresAt,
	)
	return err
}

