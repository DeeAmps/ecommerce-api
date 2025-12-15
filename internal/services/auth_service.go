// Package services - Authentication Service
//
// Chapter 4: JWT Authentication
// =============================
// Handles token generation, validation, and refresh

package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/yourusername/go-ecommerce/internal/config"
	"github.com/yourusername/go-ecommerce/internal/models"
)

// Token-related errors
var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

// Claims represents the JWT claims for our application
type Claims struct {
	UserID uuid.UUID       `json:"user_id"`
	Email  string          `json:"email"`
	Role   models.UserRole `json:"role"`
	jwt.RegisteredClaims
}

// TokenPair contains access and refresh tokens
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // seconds until access token expires
	TokenType    string `json:"token_type"`
}

// AuthService handles authentication operations
type AuthService struct {
	secretKey          []byte
	accessTokenExpiry  time.Duration
	refreshTokenExpiry time.Duration
	issuer             string
}

// NewAuthService creates a new AuthService instance
func NewAuthService(cfg *config.JWTConfig) *AuthService {
	return &AuthService{
		secretKey:          []byte(cfg.Secret),
		accessTokenExpiry:  cfg.AccessTokenExpiry,
		refreshTokenExpiry: cfg.RefreshTokenExpiry,
		issuer:             cfg.Issuer,
	}
}

// GenerateTokenPair creates both access and refresh tokens for a user
func (s *AuthService) GenerateTokenPair(user *models.User) (*TokenPair, error) {
	// Generate access token (short-lived)
	accessToken, err := s.generateToken(user, s.accessTokenExpiry, "access")
	if err != nil {
		return nil, err
	}

	// Generate refresh token (long-lived)
	refreshToken, err := s.generateToken(user, s.refreshTokenExpiry, "refresh")
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.accessTokenExpiry.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

// generateToken creates a JWT token with the specified claims
func (s *AuthService) generateToken(user *models.User, expiry time.Duration, tokenType string) (string, error) {
	now := time.Now()

	claims := &Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    s.issuer,
			Subject:   user.ID.String(),
			ID:        uuid.New().String(), // Unique token ID for potential blacklisting
			Audience:  jwt.ClaimStrings{tokenType},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secretKey)
}

// ValidateToken validates a JWT token and returns the claims
func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			// Validate the signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return s.secretKey, nil
		},
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Validate issuer
	if claims.Issuer != s.issuer {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// ValidateAccessToken validates that a token is an access token
func (s *AuthService) ValidateAccessToken(tokenString string) (*Claims, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	// Check token type (audience)
	if len(claims.Audience) == 0 || claims.Audience[0] != "access" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// ValidateRefreshToken validates that a token is a refresh token
func (s *AuthService) ValidateRefreshToken(tokenString string) (*Claims, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	// Check token type (audience)
	if len(claims.Audience) == 0 || claims.Audience[0] != "refresh" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// RefreshAccessToken creates a new access token using a valid refresh token
func (s *AuthService) RefreshAccessToken(refreshToken string, user *models.User) (string, error) {
	// Validate refresh token
	_, err := s.ValidateRefreshToken(refreshToken)
	if err != nil {
		return "", err
	}

	// Generate new access token
	return s.generateToken(user, s.accessTokenExpiry, "access")
}

// GetTokenExpiry returns the access token expiry duration
func (s *AuthService) GetTokenExpiry() time.Duration {
	return s.accessTokenExpiry
}

// GetRefreshExpiry returns the refresh token expiry duration
func (s *AuthService) GetRefreshExpiry() time.Duration {
	return s.refreshTokenExpiry
}

