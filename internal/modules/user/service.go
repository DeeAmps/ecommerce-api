// Package user - User Service
//
// Chapter 17: Modular Architecture
// ================================
// Business logic layer for user module

package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/yourusername/go-ecommerce/internal/observability"
)

// Service errors
var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidPassword    = errors.New("password must be at least 8 characters")
	ErrInvalidEmail       = errors.New("invalid email format")
)

// Service handles user business logic
type Service struct {
	repo   *Repository
	logger *observability.Logger
}

// NewService creates a new user service
func NewService(repo *Repository, logger *observability.Logger) *Service {
	return &Service{
		repo:   repo,
		logger: logger,
	}
}

// CreateUserRequest represents a create user request
type CreateUserRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone,omitempty"`
}

// CreateUser creates a new user
func (s *Service) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserDTO, error) {
	// Validate password
	if len(req.Password) < 8 {
		return nil, ErrInvalidPassword
	}

	// Check if email exists
	exists, err := s.repo.EmailExists(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEmailExists
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user entity
	now := time.Now()
	user := &UserEntity{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: string(hash),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         "customer",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if req.Phone != "" {
		user.Phone = &req.Phone
	}

	// Save to database
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	s.logger.Info("User created",
		"user_id", user.ID,
		"email", user.Email,
	)

	return toDTO(user), nil
}

// GetUserByID retrieves a user by ID
func (s *Service) GetUserByID(ctx context.Context, userID string) (*UserDTO, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toDTO(user), nil
}

// GetUserByEmail retrieves a user by email
func (s *Service) GetUserByEmail(ctx context.Context, email string) (*UserDTO, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return toDTO(user), nil
}

// ValidateCredentials validates user credentials
func (s *Service) ValidateCredentials(ctx context.Context, email, password string) (*UserDTO, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	if user.Status != "active" {
		return nil, errors.New("user account is not active")
	}

	return toDTO(user), nil
}

// UpdateUserRequest represents an update user request
type UpdateUserRequest struct {
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Phone     *string `json:"phone,omitempty"`
}

// UpdateUser updates a user
func (s *Service) UpdateUser(ctx context.Context, userID string, req *UpdateUserRequest) (*UserDTO, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.Phone != nil {
		user.Phone = req.Phone
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	s.logger.Info("User updated", "user_id", user.ID)

	return toDTO(user), nil
}

// ChangePasswordRequest represents a change password request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// ChangePassword changes a user's password
func (s *Service) ChangePassword(ctx context.Context, userID string, req *ChangePasswordRequest) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return ErrUserNotFound
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return errors.New("current password is incorrect")
	}

	// Validate new password
	if len(req.NewPassword) < 8 {
		return ErrInvalidPassword
	}

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	if err := s.repo.UpdatePassword(ctx, id, string(hash)); err != nil {
		return err
	}

	s.logger.Info("Password changed", "user_id", user.ID)

	return nil
}

// ListUsers retrieves users with pagination
func (s *Service) ListUsers(ctx context.Context, filter *UserFilter, page, pageSize int) ([]*UserDTO, int, error) {
	users, total, err := s.repo.List(ctx, filter, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*UserDTO, len(users))
	for i, user := range users {
		dtos[i] = toDTO(user)
	}

	return dtos, total, nil
}

// DeleteUser deletes a user
func (s *Service) DeleteUser(ctx context.Context, userID string) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return ErrUserNotFound
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	s.logger.Info("User deleted", "user_id", id)

	return nil
}

// toDTO converts UserEntity to UserDTO
func toDTO(user *UserEntity) *UserDTO {
	return &UserDTO{
		ID:        user.ID.String(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      user.Role,
		Status:    user.Status,
	}
}

