// Package middleware - Authentication Middleware
//
// Chapter 4: Auth Middleware
// ==========================
// Protects routes by validating JWT tokens

package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/services"
	"github.com/yourusername/go-ecommerce/internal/utils"
)

// ContextKey is a custom type for context keys
type ContextKey string

const (
	// UserClaimsKey is the context key for user claims
	UserClaimsKey ContextKey = "userClaims"
)

// AuthMiddleware validates JWT tokens and adds claims to context
func AuthMiddleware(authService *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.RespondUnauthorized(w, "Missing authorization header")
				return
			}

			// Expect "Bearer <token>"
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				utils.RespondUnauthorized(w, "Invalid authorization header format")
				return
			}

			tokenString := parts[1]
			if tokenString == "" {
				utils.RespondUnauthorized(w, "Missing token")
				return
			}

			// Validate access token
			claims, err := authService.ValidateAccessToken(tokenString)
			if err != nil {
				switch err {
				case services.ErrExpiredToken:
					utils.RespondUnauthorized(w, "Token has expired")
				default:
					utils.RespondUnauthorized(w, "Invalid token")
				}
				return
			}

			// Add claims to context
			ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuthMiddleware extracts user info if token present, but doesn't require it
func OptionalAuthMiddleware(authService *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				next.ServeHTTP(w, r)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				next.ServeHTTP(w, r)
				return
			}

			claims, err := authService.ValidateAccessToken(parts[1])
			if err == nil {
				ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
				r = r.WithContext(ctx)
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetClaimsFromContext retrieves user claims from the request context
func GetClaimsFromContext(ctx context.Context) *services.Claims {
	claims, ok := ctx.Value(UserClaimsKey).(*services.Claims)
	if !ok {
		return nil
	}
	return claims
}

// RequireRole middleware checks if the user has one of the required roles
func RequireRole(roles ...models.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaimsFromContext(r.Context())
			if claims == nil {
				utils.RespondUnauthorized(w, "Authentication required")
				return
			}

			// Check if user's role matches any of the required roles
			for _, role := range roles {
				if claims.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			utils.RespondForbidden(w, "Insufficient permissions")
		})
	}
}

// RequireAdmin is a convenience middleware for admin-only routes
func RequireAdmin() func(http.Handler) http.Handler {
	return RequireRole(models.RoleAdmin, models.RoleSuperAdmin)
}

// RequireSuperAdmin is a convenience middleware for super admin-only routes
func RequireSuperAdmin() func(http.Handler) http.Handler {
	return RequireRole(models.RoleSuperAdmin)
}

// RequireVerifiedEmail checks if the user has verified their email
func RequireVerifiedEmail(userService *services.UserService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaimsFromContext(r.Context())
			if claims == nil {
				utils.RespondUnauthorized(w, "Authentication required")
				return
			}

			// Get full user to check email verification
			user, err := userService.GetByID(r.Context(), claims.UserID)
			if err != nil {
				utils.RespondUnauthorized(w, "User not found")
				return
			}

			if !user.EmailVerified {
				utils.RespondForbidden(w, "Email verification required")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireActiveAccount checks if the user account is active
func RequireActiveAccount(userService *services.UserService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaimsFromContext(r.Context())
			if claims == nil {
				utils.RespondUnauthorized(w, "Authentication required")
				return
			}

			user, err := userService.GetByID(r.Context(), claims.UserID)
			if err != nil {
				utils.RespondUnauthorized(w, "User not found")
				return
			}

			if !user.IsActive {
				utils.RespondForbidden(w, "Account is deactivated")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

