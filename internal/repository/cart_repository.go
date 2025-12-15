// Package repository - Cart Repository
//
// Chapter 7: Shopping Cart
// ========================
// Data access layer for shopping carts

package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/yourusername/go-ecommerce/internal/models"
)

// CartRepository handles cart data access
type CartRepository struct {
	db *pgxpool.Pool
}

// NewCartRepository creates a new CartRepository
func NewCartRepository(db *pgxpool.Pool) *CartRepository {
	return &CartRepository{db: db}
}

// Create creates a new cart
func (r *CartRepository) Create(ctx context.Context, cart *models.Cart) error {
	query := `
		INSERT INTO carts (user_id, session_id, is_active, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		cart.UserID,
		cart.SessionID,
		cart.IsActive,
		cart.ExpiresAt,
	).Scan(&cart.ID, &cart.CreatedAt, &cart.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create cart: %w", err)
	}

	return nil
}

// GetByID retrieves a cart by ID
func (r *CartRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Cart, error) {
	query := `
		SELECT id, user_id, session_id, is_active, expires_at, created_at, updated_at
		FROM carts
		WHERE id = $1
	`

	cart := &models.Cart{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&cart.ID,
		&cart.UserID,
		&cart.SessionID,
		&cart.IsActive,
		&cart.ExpiresAt,
		&cart.CreatedAt,
		&cart.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	// Load cart items
	items, err := r.GetCartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	cart.Items = items

	return cart, nil
}

// GetByUserID retrieves the active cart for a user
func (r *CartRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.Cart, error) {
	query := `
		SELECT id, user_id, session_id, is_active, expires_at, created_at, updated_at
		FROM carts
		WHERE user_id = $1 AND is_active = true
		ORDER BY created_at DESC
		LIMIT 1
	`

	cart := &models.Cart{}
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&cart.ID,
		&cart.UserID,
		&cart.SessionID,
		&cart.IsActive,
		&cart.ExpiresAt,
		&cart.CreatedAt,
		&cart.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get cart by user: %w", err)
	}

	// Load cart items
	items, err := r.GetCartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	cart.Items = items

	return cart, nil
}

// GetBySessionID retrieves the active cart for a session (guest cart)
func (r *CartRepository) GetBySessionID(ctx context.Context, sessionID string) (*models.Cart, error) {
	query := `
		SELECT id, user_id, session_id, is_active, expires_at, created_at, updated_at
		FROM carts
		WHERE session_id = $1 AND is_active = true
		ORDER BY created_at DESC
		LIMIT 1
	`

	cart := &models.Cart{}
	err := r.db.QueryRow(ctx, query, sessionID).Scan(
		&cart.ID,
		&cart.UserID,
		&cart.SessionID,
		&cart.IsActive,
		&cart.ExpiresAt,
		&cart.CreatedAt,
		&cart.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get cart by session: %w", err)
	}

	// Load cart items
	items, err := r.GetCartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	cart.Items = items

	return cart, nil
}

// GetCartItems retrieves all items in a cart
func (r *CartRepository) GetCartItems(ctx context.Context, cartID uuid.UUID) ([]models.CartItem, error) {
	query := `
		SELECT ci.id, ci.cart_id, ci.product_id, ci.quantity, ci.unit_price,
			   ci.created_at, ci.updated_at,
			   p.name, p.slug, p.sku, p.stock_quantity, p.track_inventory, p.allow_backorder
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
		ORDER BY ci.created_at ASC
	`

	rows, err := r.db.Query(ctx, query, cartID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}
	defer rows.Close()

	var items []models.CartItem
	for rows.Next() {
		var item models.CartItem
		var productName, productSlug, productSKU string
		var stockQty int
		var trackInventory, allowBackorder bool

		err := rows.Scan(
			&item.ID,
			&item.CartID,
			&item.ProductID,
			&item.Quantity,
			&item.UnitPrice,
			&item.CreatedAt,
			&item.UpdatedAt,
			&productName,
			&productSlug,
			&productSKU,
			&stockQty,
			&trackInventory,
			&allowBackorder,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan cart item: %w", err)
		}

		// Attach basic product info
		item.Product = &models.Product{
			ID:             item.ProductID,
			Name:           productName,
			Slug:           productSlug,
			SKU:            productSKU,
			StockQuantity:  stockQty,
			TrackInventory: trackInventory,
			AllowBackorder: allowBackorder,
		}

		items = append(items, item)
	}

	return items, nil
}

// AddItem adds an item to the cart
func (r *CartRepository) AddItem(ctx context.Context, cartID uuid.UUID, productID uuid.UUID, quantity int, unitPrice decimal.Decimal) (*models.CartItem, error) {
	query := `
		INSERT INTO cart_items (cart_id, product_id, quantity, unit_price)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (cart_id, product_id)
		DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity, updated_at = NOW()
		RETURNING id, cart_id, product_id, quantity, unit_price, created_at, updated_at
	`

	item := &models.CartItem{}
	err := r.db.QueryRow(ctx, query, cartID, productID, quantity, unitPrice).Scan(
		&item.ID,
		&item.CartID,
		&item.ProductID,
		&item.Quantity,
		&item.UnitPrice,
		&item.CreatedAt,
		&item.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to add cart item: %w", err)
	}

	// Update cart's updated_at
	r.db.Exec(ctx, "UPDATE carts SET updated_at = NOW() WHERE id = $1", cartID)

	return item, nil
}

// UpdateItemQuantity updates the quantity of a cart item
func (r *CartRepository) UpdateItemQuantity(ctx context.Context, cartID uuid.UUID, productID uuid.UUID, quantity int) error {
	if quantity <= 0 {
		return r.RemoveItem(ctx, cartID, productID)
	}

	query := `
		UPDATE cart_items
		SET quantity = $1, updated_at = NOW()
		WHERE cart_id = $2 AND product_id = $3
	`

	result, err := r.db.Exec(ctx, query, quantity, cartID, productID)
	if err != nil {
		return fmt.Errorf("failed to update cart item: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	// Update cart's updated_at
	r.db.Exec(ctx, "UPDATE carts SET updated_at = NOW() WHERE id = $1", cartID)

	return nil
}

// RemoveItem removes an item from the cart
func (r *CartRepository) RemoveItem(ctx context.Context, cartID uuid.UUID, productID uuid.UUID) error {
	query := `DELETE FROM cart_items WHERE cart_id = $1 AND product_id = $2`

	result, err := r.db.Exec(ctx, query, cartID, productID)
	if err != nil {
		return fmt.Errorf("failed to remove cart item: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	// Update cart's updated_at
	r.db.Exec(ctx, "UPDATE carts SET updated_at = NOW() WHERE id = $1", cartID)

	return nil
}

// ClearCart removes all items from a cart
func (r *CartRepository) ClearCart(ctx context.Context, cartID uuid.UUID) error {
	query := `DELETE FROM cart_items WHERE cart_id = $1`

	_, err := r.db.Exec(ctx, query, cartID)
	if err != nil {
		return fmt.Errorf("failed to clear cart: %w", err)
	}

	// Update cart's updated_at
	r.db.Exec(ctx, "UPDATE carts SET updated_at = NOW() WHERE id = $1", cartID)

	return nil
}

// DeactivateCart marks a cart as inactive (after checkout)
func (r *CartRepository) DeactivateCart(ctx context.Context, cartID uuid.UUID) error {
	query := `UPDATE carts SET is_active = false, updated_at = NOW() WHERE id = $1`

	result, err := r.db.Exec(ctx, query, cartID)
	if err != nil {
		return fmt.Errorf("failed to deactivate cart: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// MergeGuestCart merges a guest cart into a user's cart
func (r *CartRepository) MergeGuestCart(ctx context.Context, sessionID string, userID uuid.UUID) (*uuid.UUID, error) {
	// Use the database function we created in migrations
	query := `SELECT merge_guest_cart_to_user($1, $2)`

	var resultID *uuid.UUID
	err := r.db.QueryRow(ctx, query, sessionID, userID).Scan(&resultID)
	if err != nil {
		return nil, fmt.Errorf("failed to merge guest cart: %w", err)
	}

	return resultID, nil
}

// CleanupExpiredCarts removes expired guest carts
func (r *CartRepository) CleanupExpiredCarts(ctx context.Context) (int64, error) {
	query := `
		DELETE FROM carts
		WHERE expires_at IS NOT NULL
		  AND expires_at < NOW()
		  AND user_id IS NULL
	`

	result, err := r.db.Exec(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired carts: %w", err)
	}

	return result.RowsAffected(), nil
}

// AssignCartToUser assigns a guest cart to a user
func (r *CartRepository) AssignCartToUser(ctx context.Context, cartID uuid.UUID, userID uuid.UUID) error {
	query := `
		UPDATE carts
		SET user_id = $1, session_id = NULL, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, userID, cartID)
	if err != nil {
		return fmt.Errorf("failed to assign cart to user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// GetOrCreateCart gets an existing cart or creates a new one
func (r *CartRepository) GetOrCreateCart(ctx context.Context, userID *uuid.UUID, sessionID *string) (*models.Cart, error) {
	var cart *models.Cart
	var err error

	if userID != nil {
		cart, err = r.GetByUserID(ctx, *userID)
	} else if sessionID != nil {
		cart, err = r.GetBySessionID(ctx, *sessionID)
	} else {
		return nil, fmt.Errorf("either userID or sessionID must be provided")
	}

	if err == nil {
		return cart, nil
	}

	if err != ErrNotFound {
		return nil, err
	}

	// Create new cart
	cart = &models.Cart{
		UserID:    userID,
		SessionID: sessionID,
		IsActive:  true,
	}

	// Set expiry for guest carts (7 days)
	if userID == nil {
		expiresAt := time.Now().Add(7 * 24 * time.Hour)
		cart.ExpiresAt = &expiresAt
	}

	if err := r.Create(ctx, cart); err != nil {
		return nil, err
	}

	return cart, nil
}

