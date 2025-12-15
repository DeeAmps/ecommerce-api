// Package security - API Key Authentication
//
// Chapter 15: Security Hardening
// ==============================
// API key authentication for service-to-service communication

package security

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// API key errors
var (
	ErrInvalidAPIKey = errors.New("invalid API key")
	ErrExpiredAPIKey = errors.New("API key expired")
	ErrRevokedAPIKey = errors.New("API key revoked")
)

// APIKey represents an API key
type APIKey struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	KeyPrefix   string     `json:"key_prefix"` // First 8 chars for identification
	KeyHash     string     `json:"-"`          // SHA256 hash of the full key
	Scopes      []string   `json:"scopes"`
	RateLimit   int        `json:"rate_limit"` // Requests per minute
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	IsRevoked   bool       `json:"is_revoked"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   uuid.UUID  `json:"created_by"`
}

// APIKeyService manages API keys
type APIKeyService struct {
	store APIKeyStore
}

// APIKeyStore interface for storing API keys
type APIKeyStore interface {
	Save(ctx context.Context, key *APIKey) error
	GetByPrefix(ctx context.Context, prefix string) (*APIKey, error)
	UpdateLastUsed(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, createdBy uuid.UUID) ([]*APIKey, error)
	Revoke(ctx context.Context, id uuid.UUID) error
}

// NewAPIKeyService creates a new API key service
func NewAPIKeyService(store APIKeyStore) *APIKeyService {
	return &APIKeyService{store: store}
}

// GenerateKey generates a new API key
func (s *APIKeyService) GenerateKey(ctx context.Context, name string, scopes []string, createdBy uuid.UUID, expiresAt *time.Time) (*APIKey, string, error) {
	// Generate random key (32 bytes = 64 hex chars)
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		return nil, "", fmt.Errorf("failed to generate key: %w", err)
	}

	rawKey := hex.EncodeToString(keyBytes)
	prefix := rawKey[:8]

	// Hash the key for storage
	hash := sha256.Sum256([]byte(rawKey))
	keyHash := hex.EncodeToString(hash[:])

	key := &APIKey{
		ID:        uuid.New(),
		Name:      name,
		KeyPrefix: prefix,
		KeyHash:   keyHash,
		Scopes:    scopes,
		RateLimit: 1000, // Default rate limit
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
		CreatedBy: createdBy,
	}

	if err := s.store.Save(ctx, key); err != nil {
		return nil, "", fmt.Errorf("failed to save key: %w", err)
	}

	// Return the raw key (only shown once)
	fullKey := fmt.Sprintf("%s_%s", prefix, rawKey[8:])
	return key, fullKey, nil
}

// ValidateKey validates an API key
func (s *APIKeyService) ValidateKey(ctx context.Context, rawKey string) (*APIKey, error) {
	// Parse key format: prefix_rest
	parts := strings.SplitN(rawKey, "_", 2)
	if len(parts) != 2 {
		return nil, ErrInvalidAPIKey
	}

	prefix := parts[0]
	fullKey := prefix + parts[1]

	// Get key by prefix
	key, err := s.store.GetByPrefix(ctx, prefix)
	if err != nil {
		return nil, ErrInvalidAPIKey
	}

	// Check if revoked
	if key.IsRevoked {
		return nil, ErrRevokedAPIKey
	}

	// Check expiration
	if key.ExpiresAt != nil && time.Now().After(*key.ExpiresAt) {
		return nil, ErrExpiredAPIKey
	}

	// Verify hash (constant-time comparison)
	hash := sha256.Sum256([]byte(fullKey))
	keyHash := hex.EncodeToString(hash[:])
	if subtle.ConstantTimeCompare([]byte(keyHash), []byte(key.KeyHash)) != 1 {
		return nil, ErrInvalidAPIKey
	}

	// Update last used
	s.store.UpdateLastUsed(ctx, key.ID)

	return key, nil
}

// RevokeKey revokes an API key
func (s *APIKeyService) RevokeKey(ctx context.Context, keyID uuid.UUID) error {
	return s.store.Revoke(ctx, keyID)
}

// ListKeys lists API keys for a user
func (s *APIKeyService) ListKeys(ctx context.Context, createdBy uuid.UUID) ([]*APIKey, error) {
	return s.store.List(ctx, createdBy)
}

// HasScope checks if an API key has a specific scope
func (key *APIKey) HasScope(scope string) bool {
	for _, s := range key.Scopes {
		if s == scope || s == "*" {
			return true
		}
	}
	return false
}

// ============================================================
// MIDDLEWARE
// ============================================================

// APIKeyMiddleware creates a middleware that validates API keys
func APIKeyMiddleware(service *APIKeyService, requiredScopes ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get API key from header
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				// Try Authorization header with Bearer scheme
				auth := r.Header.Get("Authorization")
				if strings.HasPrefix(auth, "Bearer ") {
					apiKey = strings.TrimPrefix(auth, "Bearer ")
				}
			}

			if apiKey == "" {
				http.Error(w, "API key required", http.StatusUnauthorized)
				return
			}

			// Validate key
			key, err := service.ValidateKey(r.Context(), apiKey)
			if err != nil {
				switch {
				case errors.Is(err, ErrInvalidAPIKey):
					http.Error(w, "Invalid API key", http.StatusUnauthorized)
				case errors.Is(err, ErrExpiredAPIKey):
					http.Error(w, "API key expired", http.StatusUnauthorized)
				case errors.Is(err, ErrRevokedAPIKey):
					http.Error(w, "API key revoked", http.StatusUnauthorized)
				default:
					http.Error(w, "Authentication error", http.StatusInternalServerError)
				}
				return
			}

			// Check required scopes
			for _, scope := range requiredScopes {
				if !key.HasScope(scope) {
					http.Error(w, "Insufficient permissions", http.StatusForbidden)
					return
				}
			}

			// Add key to context
			ctx := context.WithValue(r.Context(), apiKeyContextKey, key)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type contextKeyType string

const apiKeyContextKey contextKeyType = "apiKey"

// GetAPIKeyFromContext retrieves the API key from context
func GetAPIKeyFromContext(ctx context.Context) *APIKey {
	if key, ok := ctx.Value(apiKeyContextKey).(*APIKey); ok {
		return key
	}
	return nil
}

