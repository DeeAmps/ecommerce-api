// Package user - User Repository Interface
//
// Chapter 16: Domain-Driven Design
// ================================
// Repository interface for user aggregate persistence

package user

import (
	"context"

	"github.com/google/uuid"
)

// Repository defines the interface for user persistence
// This is a domain-level interface - implementation is in infrastructure layer
type Repository interface {
	// Save persists a user (create or update)
	Save(ctx context.Context, user *User) error

	// FindByID retrieves a user by ID
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)

	// FindByEmail retrieves a user by email
	FindByEmail(ctx context.Context, email Email) (*User, error)

	// Exists checks if a user with the given email exists
	Exists(ctx context.Context, email Email) (bool, error)

	// Delete removes a user (soft delete recommended)
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves users with pagination
	List(ctx context.Context, filter *Filter, page, pageSize int) ([]*User, int, error)
}

// Filter represents filtering options for user queries
type Filter struct {
	Status *UserStatus
	Role   *UserRole
	Search string
}

// UnitOfWork provides transaction support
type UnitOfWork interface {
	Begin(ctx context.Context) (context.Context, error)
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

