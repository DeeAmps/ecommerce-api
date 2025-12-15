// Package repository - Address Repository
//
// Chapter 8: Order Processing
// ===========================
// Data access layer for user addresses

package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourusername/go-ecommerce/internal/models"
)

// AddressRepository handles address data access
type AddressRepository struct {
	db *pgxpool.Pool
}

// NewAddressRepository creates a new AddressRepository
func NewAddressRepository(db *pgxpool.Pool) *AddressRepository {
	return &AddressRepository{db: db}
}

// Create creates a new address
func (r *AddressRepository) Create(ctx context.Context, address *models.Address) error {
	query := `
		INSERT INTO addresses (
			user_id, type, is_default, first_name, last_name, company,
			address_line1, address_line2, city, state, postal_code, country, phone
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		address.UserID,
		address.Type,
		address.IsDefault,
		address.FirstName,
		address.LastName,
		address.Company,
		address.AddressLine1,
		address.AddressLine2,
		address.City,
		address.State,
		address.PostalCode,
		address.Country,
		address.Phone,
	).Scan(&address.ID, &address.CreatedAt, &address.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create address: %w", err)
	}

	return nil
}

// GetByID retrieves an address by ID
func (r *AddressRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Address, error) {
	query := `
		SELECT id, user_id, type, is_default, first_name, last_name, company,
			   address_line1, address_line2, city, state, postal_code, country,
			   phone, created_at, updated_at
		FROM addresses
		WHERE id = $1
	`

	address := &models.Address{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&address.ID,
		&address.UserID,
		&address.Type,
		&address.IsDefault,
		&address.FirstName,
		&address.LastName,
		&address.Company,
		&address.AddressLine1,
		&address.AddressLine2,
		&address.City,
		&address.State,
		&address.PostalCode,
		&address.Country,
		&address.Phone,
		&address.CreatedAt,
		&address.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get address: %w", err)
	}

	return address, nil
}

// GetByUserID retrieves all addresses for a user
func (r *AddressRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Address, error) {
	query := `
		SELECT id, user_id, type, is_default, first_name, last_name, company,
			   address_line1, address_line2, city, state, postal_code, country,
			   phone, created_at, updated_at
		FROM addresses
		WHERE user_id = $1
		ORDER BY is_default DESC, created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get addresses: %w", err)
	}
	defer rows.Close()

	var addresses []*models.Address
	for rows.Next() {
		address := &models.Address{}
		err := rows.Scan(
			&address.ID,
			&address.UserID,
			&address.Type,
			&address.IsDefault,
			&address.FirstName,
			&address.LastName,
			&address.Company,
			&address.AddressLine1,
			&address.AddressLine2,
			&address.City,
			&address.State,
			&address.PostalCode,
			&address.Country,
			&address.Phone,
			&address.CreatedAt,
			&address.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan address: %w", err)
		}
		addresses = append(addresses, address)
	}

	return addresses, nil
}

// GetDefaultByType retrieves the default address of a specific type for a user
func (r *AddressRepository) GetDefaultByType(ctx context.Context, userID uuid.UUID, addressType models.AddressType) (*models.Address, error) {
	query := `
		SELECT id, user_id, type, is_default, first_name, last_name, company,
			   address_line1, address_line2, city, state, postal_code, country,
			   phone, created_at, updated_at
		FROM addresses
		WHERE user_id = $1 AND type = $2 AND is_default = true
		LIMIT 1
	`

	address := &models.Address{}
	err := r.db.QueryRow(ctx, query, userID, addressType).Scan(
		&address.ID,
		&address.UserID,
		&address.Type,
		&address.IsDefault,
		&address.FirstName,
		&address.LastName,
		&address.Company,
		&address.AddressLine1,
		&address.AddressLine2,
		&address.City,
		&address.State,
		&address.PostalCode,
		&address.Country,
		&address.Phone,
		&address.CreatedAt,
		&address.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get default address: %w", err)
	}

	return address, nil
}

// Update updates an address
func (r *AddressRepository) Update(ctx context.Context, address *models.Address) error {
	query := `
		UPDATE addresses SET
			is_default = $1, first_name = $2, last_name = $3, company = $4,
			address_line1 = $5, address_line2 = $6, city = $7, state = $8,
			postal_code = $9, country = $10, phone = $11, updated_at = NOW()
		WHERE id = $12
		RETURNING updated_at
	`

	err := r.db.QueryRow(ctx, query,
		address.IsDefault,
		address.FirstName,
		address.LastName,
		address.Company,
		address.AddressLine1,
		address.AddressLine2,
		address.City,
		address.State,
		address.PostalCode,
		address.Country,
		address.Phone,
		address.ID,
	).Scan(&address.UpdatedAt)

	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrNotFound
		}
		return fmt.Errorf("failed to update address: %w", err)
	}

	return nil
}

// Delete removes an address
func (r *AddressRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM addresses WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete address: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

// SetDefault sets an address as the default for its type
func (r *AddressRepository) SetDefault(ctx context.Context, id uuid.UUID) error {
	// Get the address to find user and type
	address, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Unset other defaults of the same type
	unsetQuery := `
		UPDATE addresses
		SET is_default = false
		WHERE user_id = $1 AND type = $2 AND id != $3 AND is_default = true
	`
	_, err = r.db.Exec(ctx, unsetQuery, address.UserID, address.Type, id)
	if err != nil {
		return fmt.Errorf("failed to unset other defaults: %w", err)
	}

	// Set this address as default
	setQuery := `UPDATE addresses SET is_default = true, updated_at = NOW() WHERE id = $1`
	_, err = r.db.Exec(ctx, setQuery, id)
	if err != nil {
		return fmt.Errorf("failed to set default: %w", err)
	}

	return nil
}

// ValidateOwnership checks if an address belongs to a user
func (r *AddressRepository) ValidateOwnership(ctx context.Context, addressID, userID uuid.UUID) error {
	query := `SELECT EXISTS(SELECT 1 FROM addresses WHERE id = $1 AND user_id = $2)`

	var exists bool
	err := r.db.QueryRow(ctx, query, addressID, userID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to validate ownership: %w", err)
	}

	if !exists {
		return ErrNotFound
	}

	return nil
}

