// Package user - User Module
//
// Chapter 17: Modular Architecture
// ================================
// Self-contained user module with clear boundaries

package user

import (
	"context"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourusername/go-ecommerce/internal/observability"
)

// Module represents the user module
type Module struct {
	repository *Repository
	service    *Service
	handler    *Handler
	logger     *observability.Logger
}

// Config holds module configuration
type Config struct {
	DB     *pgxpool.Pool
	Logger *observability.Logger
}

// NewModule creates a new user module
func NewModule(cfg *Config) *Module {
	repo := NewRepository(cfg.DB)
	service := NewService(repo, cfg.Logger)
	handler := NewHandler(service, cfg.Logger)

	return &Module{
		repository: repo,
		service:    service,
		handler:    handler,
		logger:     cfg.Logger,
	}
}

// RegisterRoutes registers HTTP routes for this module
func (m *Module) RegisterRoutes(r chi.Router) {
	m.handler.RegisterRoutes(r)
}

// Service returns the module's service for inter-module communication
func (m *Module) Service() *Service {
	return m.service
}

// ============================================================
// PUBLIC API (what other modules can use)
// ============================================================

// UserDTO is the public data transfer object for users
type UserDTO struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
	Status    string `json:"status"`
}

// GetUserByID returns a user by ID (public API)
func (m *Module) GetUserByID(ctx context.Context, userID string) (*UserDTO, error) {
	return m.service.GetUserByID(ctx, userID)
}

// GetUserByEmail returns a user by email (public API)
func (m *Module) GetUserByEmail(ctx context.Context, email string) (*UserDTO, error) {
	return m.service.GetUserByEmail(ctx, email)
}

// ValidateCredentials validates user credentials (public API)
func (m *Module) ValidateCredentials(ctx context.Context, email, password string) (*UserDTO, error) {
	return m.service.ValidateCredentials(ctx, email, password)
}

