# Chapter 5: Input Validation & Error Handling

> **Branch:** `chapter-05-validation-errors`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Implement comprehensive input validation
- Create custom validation rules
- Build a structured error handling system
- Add request ID tracking for debugging
- Understand validation best practices

---

## 📚 Prerequisites

- Completed Chapters 1-4
- Understanding of HTTP error codes

---

## 🔍 Why Validation Matters

### Security
- Prevent SQL injection
- Block XSS attacks
- Avoid buffer overflows

### Data Integrity
- Ensure consistent data
- Prevent invalid states
- Maintain database constraints

### User Experience
- Clear error messages
- Immediate feedback
- Guided corrections

---

## 📖 Step-by-Step Tutorial

### Step 1: Setting Up go-playground/validator

```go
// internal/utils/validator.go
package utils

import (
    "reflect"
    "strings"
    "github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
    validate = validator.New()
    
    // Use JSON tag names in errors
    validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
        name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
        if name == "-" {
            return ""
        }
        return name
    })
}
```

### Step 2: Common Validation Tags

```go
type CreateUserRequest struct {
    Email     string `json:"email" validate:"required,email,max=255"`
    Password  string `json:"password" validate:"required,min=8,max=72"`
    FirstName string `json:"first_name" validate:"required,max=100"`
    Age       int    `json:"age" validate:"omitempty,min=18,max=120"`
    Website   string `json:"website" validate:"omitempty,url"`
    Phone     string `json:"phone" validate:"omitempty,e164"`
}
```

| Tag | Description | Example |
|-----|-------------|---------|
| `required` | Field must be present | `validate:"required"` |
| `email` | Valid email format | `validate:"email"` |
| `min` | Minimum value/length | `validate:"min=8"` |
| `max` | Maximum value/length | `validate:"max=255"` |
| `len` | Exact length | `validate:"len=2"` |
| `uuid` | Valid UUID | `validate:"uuid"` |
| `url` | Valid URL | `validate:"url"` |
| `oneof` | One of values | `validate:"oneof=active inactive"` |
| `gt` | Greater than | `validate:"gt=0"` |
| `gte` | Greater than or equal | `validate:"gte=0"` |
| `eqfield` | Equal to another field | `validate:"eqfield=Password"` |
| `nefield` | Not equal to field | `validate:"nefield=OldPassword"` |

### Step 3: Custom Validation Rules

```go
// Register custom validator
func init() {
    validate.RegisterValidation("slug", validateSlug)
    validate.RegisterValidation("password_strength", validatePasswordStrength)
}

// Custom slug validator
func validateSlug(fl validator.FieldLevel) bool {
    slug := fl.Field().String()
    // Only allow lowercase letters, numbers, and hyphens
    matched, _ := regexp.MatchString("^[a-z0-9]+(-[a-z0-9]+)*$", slug)
    return matched
}

// Custom password strength validator
func validatePasswordStrength(fl validator.FieldLevel) bool {
    password := fl.Field().String()
    
    hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
    hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
    hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
    hasSpecial := regexp.MustCompile(`[!@#$%^&*]`).MatchString(password)
    
    return hasUpper && hasLower && hasNumber && hasSpecial
}
```

### Step 4: Structured Error Responses

```go
// internal/errors/errors.go
package errors

type AppError struct {
    Code       string                 `json:"code"`
    Message    string                 `json:"message"`
    Details    map[string]interface{} `json:"details,omitempty"`
    HTTPStatus int                    `json:"-"`
    Err        error                  `json:"-"`
}

func (e *AppError) Error() string {
    return e.Message
}

func NewValidationError(details map[string]string) *AppError {
    d := make(map[string]interface{})
    for k, v := range details {
        d[k] = v
    }
    return &AppError{
        Code:       "VALIDATION_ERROR",
        Message:    "Validation failed",
        Details:    d,
        HTTPStatus: http.StatusBadRequest,
    }
}

func NewNotFoundError(resource string) *AppError {
    return &AppError{
        Code:       "NOT_FOUND",
        Message:    resource + " not found",
        HTTPStatus: http.StatusNotFound,
    }
}
```

### Step 5: Error Handler Middleware

```go
// internal/middleware/error_handler.go
package middleware

func ErrorHandler(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Create a response recorder to capture panics
        defer func() {
            if err := recover(); err != nil {
                log.Error().
                    Interface("error", err).
                    Str("request_id", GetRequestID(r.Context())).
                    Msg("Panic recovered")
                
                utils.RespondInternalError(w, fmt.Errorf("%v", err))
            }
        }()
        
        next.ServeHTTP(w, r)
    })
}
```

### Step 6: Request ID Tracking

```go
// Every request gets a unique ID for tracing
func RequestIDMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        requestID := r.Header.Get("X-Request-ID")
        if requestID == "" {
            requestID = uuid.New().String()
        }
        
        // Add to context
        ctx := context.WithValue(r.Context(), RequestIDKey, requestID)
        
        // Add to response headers
        w.Header().Set("X-Request-ID", requestID)
        
        // Add to logger
        log.Logger = log.With().Str("request_id", requestID).Logger()
        
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

---

## 🎯 Error Response Examples

### Validation Error

```json
{
    "success": false,
    "error": {
        "code": "VALIDATION_ERROR",
        "message": "Validation failed",
        "details": {
            "email": "Invalid email format",
            "password": "Must be at least 8 characters",
            "first_name": "This field is required"
        }
    }
}
```

### Not Found Error

```json
{
    "success": false,
    "error": {
        "code": "NOT_FOUND",
        "message": "User not found"
    }
}
```

### Internal Error (Safe for production)

```json
{
    "success": false,
    "error": {
        "code": "INTERNAL_ERROR",
        "message": "An internal error occurred"
    }
}
```

---

## 📝 Best Practices

### 1. Validate at the Edge
```go
// Validate immediately after decoding
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        utils.RespondError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid JSON")
        return
    }
    
    // Validate right away
    if errors := utils.Validate(req); len(errors) > 0 {
        utils.RespondValidationError(w, errors)
        return
    }
    
    // Continue with business logic...
}
```

### 2. Never Trust Client Input
```go
// Even with validation, sanitize data
func sanitizeInput(input string) string {
    // Remove potential XSS
    input = html.EscapeString(input)
    // Trim whitespace
    input = strings.TrimSpace(input)
    return input
}
```

### 3. Human-Readable Messages
```go
// Bad
"field email failed validation for tag 'email'"

// Good
"Invalid email format"
```

### 4. Include Request ID in Errors
```go
// For debugging production issues
log.Error().
    Str("request_id", requestID).
    Err(err).
    Msg("Database error")
```

---

## 📝 Exercises

1. **Add custom validator** for credit card numbers

2. **Create validation rules** for product prices (positive, max 2 decimals)

3. **Implement rate limiting** for validation errors (prevent brute force)

4. **Add localized error messages** (English, Spanish)

---

## 🔜 Next Chapter

In **Chapter 6: Product Catalog**, we'll:
- Build complete CRUD for products
- Handle product images
- Implement categories and tags
- Add advanced filtering

---

## 📚 Additional Resources

- [go-playground/validator](https://github.com/go-playground/validator)
- [OWASP Input Validation Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html)
- [HTTP Status Codes](https://httpstatuses.com/)

