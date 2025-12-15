// Package integration - User Integration Tests
//
// Chapter 10: Testing Strategies
// ==============================
// Integration tests for user operations

package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_Create(t *testing.T) {
	// Skip if no test DB
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	// Cleanup
	defer CleanupTable("users")

	ctx := context.Background()

	// Create user
	query := `
		INSERT INTO users (email, password_hash, first_name, last_name)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	var userID uuid.UUID
	err := TestDB.QueryRow(ctx, query,
		"integration@test.com",
		"$2a$10$hashedpassword",
		"Integration",
		"Test",
	).Scan(&userID)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, userID)
}

func TestUserRepository_GetByEmail(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("users")

	ctx := context.Background()

	// Seed test user
	email := "findme@test.com"
	seedQuery := `
		INSERT INTO users (email, password_hash, first_name, last_name)
		VALUES ($1, '$2a$10$xxx', 'Find', 'Me')
	`
	_, err := TestDB.Exec(ctx, seedQuery, email)
	require.NoError(t, err)

	// Find user
	findQuery := `SELECT id, email, first_name, last_name FROM users WHERE email = $1`
	
	var id uuid.UUID
	var foundEmail, firstName, lastName string
	
	err = TestDB.QueryRow(ctx, findQuery, email).Scan(&id, &foundEmail, &firstName, &lastName)
	require.NoError(t, err)

	assert.Equal(t, email, foundEmail)
	assert.Equal(t, "Find", firstName)
	assert.Equal(t, "Me", lastName)
}

func TestUserRepository_UniqueEmailConstraint(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("users")

	ctx := context.Background()

	// Create first user
	email := "unique@test.com"
	query := `
		INSERT INTO users (email, password_hash, first_name, last_name)
		VALUES ($1, '$2a$10$xxx', 'First', 'User')
	`
	_, err := TestDB.Exec(ctx, query, email)
	require.NoError(t, err)

	// Try to create second user with same email
	_, err = TestDB.Exec(ctx, query, email)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate key")
}

func TestUserRepository_UpdateUser(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("users")

	ctx := context.Background()

	// Create user
	createQuery := `
		INSERT INTO users (email, password_hash, first_name, last_name)
		VALUES ('update@test.com', '$2a$10$xxx', 'Original', 'Name')
		RETURNING id
	`
	var userID uuid.UUID
	err := TestDB.QueryRow(ctx, createQuery).Scan(&userID)
	require.NoError(t, err)

	// Update user
	updateQuery := `UPDATE users SET first_name = $1, last_name = $2 WHERE id = $3`
	_, err = TestDB.Exec(ctx, updateQuery, "Updated", "Person", userID)
	require.NoError(t, err)

	// Verify update
	verifyQuery := `SELECT first_name, last_name FROM users WHERE id = $1`
	var firstName, lastName string
	err = TestDB.QueryRow(ctx, verifyQuery, userID).Scan(&firstName, &lastName)
	require.NoError(t, err)

	assert.Equal(t, "Updated", firstName)
	assert.Equal(t, "Person", lastName)
}

func TestUserRepository_SoftDelete(t *testing.T) {
	if TestDB == nil {
		t.Skip("Test database not available")
	}

	defer CleanupTable("users")

	ctx := context.Background()

	// Create user
	createQuery := `
		INSERT INTO users (email, password_hash, first_name, last_name, is_active)
		VALUES ('delete@test.com', '$2a$10$xxx', 'To', 'Delete', true)
		RETURNING id
	`
	var userID uuid.UUID
	err := TestDB.QueryRow(ctx, createQuery).Scan(&userID)
	require.NoError(t, err)

	// Soft delete
	deleteQuery := `UPDATE users SET is_active = false WHERE id = $1`
	_, err = TestDB.Exec(ctx, deleteQuery, userID)
	require.NoError(t, err)

	// Verify user still exists but is inactive
	verifyQuery := `SELECT is_active FROM users WHERE id = $1`
	var isActive bool
	err = TestDB.QueryRow(ctx, verifyQuery, userID).Scan(&isActive)
	require.NoError(t, err)

	assert.False(t, isActive)
}

