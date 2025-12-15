# Chapter 4: User Management & Authentication

> **Branch:** `chapter-04-authentication`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Implement secure JWT authentication
- Create access and refresh token system
- Build authentication middleware
- Implement role-based access control (RBAC)
- Handle token refresh and logout

---

## 📚 Prerequisites

- Completed Chapters 1-3
- Understanding of HTTP headers and cookies

---

## 🔐 JWT Authentication Overview

### What is JWT?

JSON Web Token (JWT) is a compact, URL-safe means of representing claims between two parties.

**Structure:**
```
header.payload.signature

eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.  <- Header (Base64)
eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4iLCJpYXQiOjE1MTYyMzkwMjJ9.  <- Payload (Base64)
SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c  <- Signature
```

### Our Token Strategy

| Token Type | Purpose | Expiry | Storage |
|------------|---------|--------|---------|
| Access Token | API authentication | 15 minutes | Memory |
| Refresh Token | Get new access token | 7 days | HttpOnly Cookie |

---

## 📖 Step-by-Step Tutorial

### Step 1: JWT Service Implementation

```go
// internal/services/auth_service.go
package services

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
)

type Claims struct {
    UserID uuid.UUID `json:"user_id"`
    Email  string    `json:"email"`
    Role   string    `json:"role"`
    jwt.RegisteredClaims
}

type AuthService struct {
    secretKey          []byte
    accessTokenExpiry  time.Duration
    refreshTokenExpiry time.Duration
    issuer             string
}

func NewAuthService(secret string, accessExpiry, refreshExpiry time.Duration) *AuthService {
    return &AuthService{
        secretKey:          []byte(secret),
        accessTokenExpiry:  accessExpiry,
        refreshTokenExpiry: refreshExpiry,
        issuer:             "go-ecommerce",
    }
}

func (s *AuthService) GenerateTokenPair(user *models.User) (*TokenPair, error) {
    accessToken, err := s.generateToken(user, s.accessTokenExpiry)
    if err != nil {
        return nil, err
    }

    refreshToken, err := s.generateToken(user, s.refreshTokenExpiry)
    if err != nil {
        return nil, err
    }

    return &TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    int64(s.accessTokenExpiry.Seconds()),
    }, nil
}

func (s *AuthService) generateToken(user *models.User, expiry time.Duration) (string, error) {
    claims := &Claims{
        UserID: user.ID,
        Email:  user.Email,
        Role:   string(user.Role),
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    s.issuer,
            Subject:   user.ID.String(),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(s.secretKey)
}

func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
        return s.secretKey, nil
    })

    if err != nil {
        return nil, err
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, errors.New("invalid token")
    }

    return claims, nil
}
```

### Step 2: Authentication Middleware

```go
// internal/middleware/auth.go
package middleware

import (
    "context"
    "net/http"
    "strings"

    "github.com/yourusername/go-ecommerce/internal/services"
    "github.com/yourusername/go-ecommerce/internal/utils"
)

type contextKey string

const UserContextKey contextKey = "user"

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
            parts := strings.Split(authHeader, " ")
            if len(parts) != 2 || parts[0] != "Bearer" {
                utils.RespondUnauthorized(w, "Invalid authorization header format")
                return
            }

            // Validate token
            claims, err := authService.ValidateToken(parts[1])
            if err != nil {
                utils.RespondUnauthorized(w, "Invalid or expired token")
                return
            }

            // Add claims to context
            ctx := context.WithValue(r.Context(), UserContextKey, claims)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

// GetUserFromContext retrieves user claims from context
func GetUserFromContext(ctx context.Context) *services.Claims {
    claims, ok := ctx.Value(UserContextKey).(*services.Claims)
    if !ok {
        return nil
    }
    return claims
}
```

### Step 3: Role-Based Access Control

```go
// internal/middleware/rbac.go
package middleware

import (
    "net/http"

    "github.com/yourusername/go-ecommerce/internal/models"
    "github.com/yourusername/go-ecommerce/internal/utils"
)

// RequireRole middleware checks if user has required role
func RequireRole(roles ...models.UserRole) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims := GetUserFromContext(r.Context())
            if claims == nil {
                utils.RespondUnauthorized(w, "")
                return
            }

            userRole := models.UserRole(claims.Role)
            for _, role := range roles {
                if userRole == role {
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
```

### Step 4: Protected Routes Setup

```go
// In your router setup
func setupRouter(cfg *config.Config, services *Services) *chi.Mux {
    r := chi.NewRouter()
    
    // Public routes
    r.Route("/api/v1", func(r chi.Router) {
        r.Post("/users/register", userHandler.Register)
        r.Post("/users/login", userHandler.Login)
        r.Post("/users/refresh-token", authHandler.RefreshToken)
    })
    
    // Protected routes
    r.Route("/api/v1", func(r chi.Router) {
        r.Use(middleware.AuthMiddleware(authService))
        
        // Any authenticated user
        r.Get("/users/me", userHandler.GetCurrentUser)
        r.Put("/users/me", userHandler.UpdateCurrentUser)
        
        // Admin only routes
        r.Group(func(r chi.Router) {
            r.Use(middleware.RequireAdmin())
            r.Get("/users", userHandler.List)
            r.Delete("/users/{id}", userHandler.Delete)
        })
    })
    
    return r
}
```

---

## 🔄 Token Refresh Flow

```
1. Client sends request with expired access token
2. Server returns 401 Unauthorized
3. Client sends refresh token to /refresh-token endpoint
4. Server validates refresh token
5. Server issues new access token
6. Client retries original request with new token
```

### Refresh Token Endpoint

```go
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
    // Get refresh token from cookie or body
    refreshToken := r.Header.Get("X-Refresh-Token")
    if refreshToken == "" {
        cookie, err := r.Cookie("refresh_token")
        if err != nil {
            utils.RespondUnauthorized(w, "Refresh token required")
            return
        }
        refreshToken = cookie.Value
    }

    // Validate refresh token
    claims, err := h.authService.ValidateToken(refreshToken)
    if err != nil {
        utils.RespondUnauthorized(w, "Invalid refresh token")
        return
    }

    // Get user
    user, err := h.userService.GetByID(r.Context(), claims.UserID)
    if err != nil {
        utils.RespondUnauthorized(w, "User not found")
        return
    }

    // Generate new tokens
    tokens, err := h.authService.GenerateTokenPair(user)
    if err != nil {
        utils.RespondInternalError(w, err)
        return
    }

    utils.RespondOK(w, tokens)
}
```

---

## 🔒 Security Best Practices

### 1. Token Security

```go
// Never log tokens
log.Info().Str("user_id", claims.UserID.String()).Msg("User authenticated")
// NOT: log.Info().Str("token", token).Msg("...")

// Use strong secrets
const minSecretLength = 32 // bytes

// Rotate secrets periodically
// Store secrets in environment variables
```

### 2. Password Security

```go
// Use bcrypt with appropriate cost
const bcryptCost = 12 // Adjust based on hardware

// Validate password strength
func validatePasswordStrength(password string) error {
    if len(password) < 8 {
        return errors.New("password too short")
    }
    // Add more checks: uppercase, lowercase, numbers, special chars
    return nil
}
```

### 3. Rate Limiting Login Attempts

```go
// Track failed attempts per IP and user
type LoginAttempt struct {
    Count     int
    LastTry   time.Time
    LockedUntil time.Time
}

// Lock after 5 failed attempts for 15 minutes
const maxAttempts = 5
const lockDuration = 15 * time.Minute
```

---

## 📝 Exercises

1. **Implement logout** by invalidating refresh tokens

2. **Add token blacklist** using Redis for invalidated tokens

3. **Implement email verification** before allowing login

4. **Add OAuth2** support for Google/GitHub login

---

## 🔜 Next Chapter

In **Chapter 5: Input Validation & Error Handling**, we'll:
- Implement comprehensive input validation
- Create custom validation rules
- Build structured error responses
- Add request ID tracking

---

## 📚 Additional Resources

- [JWT.io](https://jwt.io/)
- [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [golang-jwt Documentation](https://github.com/golang-jwt/jwt)

