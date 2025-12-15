// Package services - User Service Tests
//
// Chapter 10: Testing Strategies
// ==============================
// Unit tests demonstrating testing patterns

package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

// ============================================================
// PASSWORD HASHING TESTS
// ============================================================

func TestPasswordHashing(t *testing.T) {
	password := "password123"

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	assert.NoError(t, err)
	assert.NotEmpty(t, hashedPassword)

	// Verify correct password
	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
	assert.NoError(t, err)

	// Verify incorrect password fails
	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte("wrongpassword"))
	assert.Error(t, err)
}

func TestPasswordVerification(t *testing.T) {
	// Generate a fresh hash for testing
	password := "password123"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	tests := []struct {
		name           string
		password       string
		hashedPassword []byte
		shouldMatch    bool
	}{
		{
			name:           "correct password",
			password:       "password123",
			hashedPassword: hashedPassword,
			shouldMatch:    true,
		},
		{
			name:           "incorrect password",
			password:       "wrongpassword",
			hashedPassword: hashedPassword,
			shouldMatch:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := bcrypt.CompareHashAndPassword(tt.hashedPassword, []byte(tt.password))
			if tt.shouldMatch {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

// ============================================================
// SERVICE ERROR TESTS
// ============================================================

func TestServiceErrors(t *testing.T) {
	// Test that our custom errors are defined correctly
	assert.NotNil(t, ErrUserNotFound)
	assert.NotNil(t, ErrEmailAlreadyExists)
	assert.NotNil(t, ErrInvalidCredentials)

	// Test error messages
	assert.Equal(t, "user not found", ErrUserNotFound.Error())
	assert.Equal(t, "email already exists", ErrEmailAlreadyExists.Error())
	assert.Equal(t, "invalid email or password", ErrInvalidCredentials.Error())
}

// ============================================================
// BENCHMARK TESTS
// ============================================================

func BenchmarkPasswordHashing(b *testing.B) {
	password := "password123"
	for i := 0; i < b.N; i++ {
		bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	}
}

func BenchmarkPasswordVerification(b *testing.B) {
	password := "password123"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
	}
}

// ============================================================
// MOCK REPOSITORY PATTERN (for documentation)
// ============================================================
// This demonstrates how to create mocks for testing services.
// In a production codebase, you would:
// 1. Define interfaces for repositories
// 2. Have services depend on interfaces, not concrete types
// 3. Create mock implementations for testing
//
// Example interface:
// type UserRepositoryInterface interface {
//     Create(ctx context.Context, user *models.User) error
//     GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
//     GetByEmail(ctx context.Context, email string) (*models.User, error)
//     Update(ctx context.Context, user *models.User) error
//     Delete(ctx context.Context, id uuid.UUID) error
// }
//
// Then in tests:
// mockRepo := new(MockUserRepository)
// mockRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(&models.User{...}, nil)
// service := NewUserService(mockRepo)
// user, err := service.GetByEmail(ctx, "test@example.com")
