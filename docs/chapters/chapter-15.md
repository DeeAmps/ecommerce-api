# Chapter 15: Security Hardening

> **Branch:** `chapter-15-security-hardening`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Implement security headers
- Configure CORS properly
- Add input sanitization
- Create API key authentication
- Implement audit logging

---

## 📚 Prerequisites

- Completed Chapters 1-14
- Understanding of web security concepts
- Familiarity with OWASP Top 10

---

## 🔐 Security Overview

### Defense in Depth

```
┌─────────────────────────────────────────────────────────────┐
│                    Security Layers                           │
│                                                              │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ 1. Network Layer: Firewall, Rate Limiting               ││
│  ├─────────────────────────────────────────────────────────┤│
│  │ 2. Transport Layer: HTTPS, TLS 1.3                      ││
│  ├─────────────────────────────────────────────────────────┤│
│  │ 3. Application Layer: Auth, Headers, CORS               ││
│  ├─────────────────────────────────────────────────────────┤│
│  │ 4. Data Layer: Sanitization, Validation                 ││
│  ├─────────────────────────────────────────────────────────┤│
│  │ 5. Database Layer: Prepared Statements, Encryption      ││
│  └─────────────────────────────────────────────────────────┘│
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 Security Headers

### Implementation

```go
func SecurityHeaders() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Prevent MIME type sniffing
            w.Header().Set("X-Content-Type-Options", "nosniff")

            // Prevent clickjacking
            w.Header().Set("X-Frame-Options", "DENY")

            // XSS protection
            w.Header().Set("X-XSS-Protection", "1; mode=block")

            // HTTPS only
            w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

            // Content Security Policy
            w.Header().Set("Content-Security-Policy", "default-src 'self'")

            // Referrer policy
            w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

            next.ServeHTTP(w, r)
        })
    }
}
```

### Header Reference

| Header | Purpose |
|--------|---------|
| `X-Content-Type-Options` | Prevent MIME sniffing |
| `X-Frame-Options` | Prevent clickjacking |
| `X-XSS-Protection` | XSS filter (legacy) |
| `Strict-Transport-Security` | Force HTTPS |
| `Content-Security-Policy` | Control resource loading |
| `Referrer-Policy` | Control referrer info |
| `Permissions-Policy` | Control browser features |

---

## 📖 CORS Configuration

### Proper CORS Setup

```go
func CORS(cfg *CORSConfig) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            origin := r.Header.Get("Origin")

            // Check if origin is allowed
            if isOriginAllowed(origin, cfg.AllowedOrigins) {
                w.Header().Set("Access-Control-Allow-Origin", origin)
            }

            // Handle preflight
            if r.Method == http.MethodOptions {
                w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
                w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
                w.Header().Set("Access-Control-Max-Age", "86400")
                w.WriteHeader(http.StatusNoContent)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

### Configuration

```go
&CORSConfig{
    AllowedOrigins:   []string{"https://myapp.com", "https://admin.myapp.com"},
    AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
    AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Request-ID"},
    AllowCredentials: true,
    MaxAge:           86400,
}
```

---

## 📖 Input Sanitization

### Sanitization Functions

```go
// HTML escape
func (s *Sanitizer) SanitizeString(input string) string {
    input = strings.TrimSpace(input)
    input = html.EscapeString(input)
    input = strings.ReplaceAll(input, "\x00", "")
    return input
}

// Email sanitization
func (s *Sanitizer) SanitizeEmail(email string) string {
    email = strings.TrimSpace(strings.ToLower(email))
    // Keep only valid email characters
    var result strings.Builder
    for _, r := range email {
        if unicode.IsLetter(r) || unicode.IsDigit(r) || 
           r == '@' || r == '.' || r == '-' || r == '_' {
            result.WriteRune(r)
        }
    }
    return result.String()
}

// Slug sanitization
func (s *Sanitizer) SanitizeSlug(input string) string {
    input = strings.ToLower(input)
    input = strings.ReplaceAll(input, " ", "-")
    reg := regexp.MustCompile(`[^a-z0-9-]`)
    input = reg.ReplaceAllString(input, "")
    return strings.Trim(input, "-")
}
```

### SQL Injection Detection

```go
func ContainsSQLInjection(input string) bool {
    patterns := []string{
        "'", "\"", ";", "--", "/*", "*/",
        "union", "select", "insert", "delete", "drop",
        "1=1", "or 1=",
    }
    
    lowerInput := strings.ToLower(input)
    for _, pattern := range patterns {
        if strings.Contains(lowerInput, pattern) {
            return true
        }
    }
    return false
}
```

---

## 📖 API Key Authentication

### Key Generation

```go
func (s *APIKeyService) GenerateKey(ctx context.Context, name string, scopes []string, createdBy uuid.UUID) (*APIKey, string, error) {
    // Generate 32 random bytes
    keyBytes := make([]byte, 32)
    rand.Read(keyBytes)
    
    rawKey := hex.EncodeToString(keyBytes)
    prefix := rawKey[:8]
    
    // Hash for storage
    hash := sha256.Sum256([]byte(rawKey))
    keyHash := hex.EncodeToString(hash[:])
    
    key := &APIKey{
        ID:        uuid.New(),
        Name:      name,
        KeyPrefix: prefix,
        KeyHash:   keyHash,
        Scopes:    scopes,
    }
    
    s.store.Save(ctx, key)
    
    // Return full key (shown once)
    return key, fmt.Sprintf("%s_%s", prefix, rawKey[8:]), nil
}
```

### Validation

```go
func (s *APIKeyService) ValidateKey(ctx context.Context, rawKey string) (*APIKey, error) {
    parts := strings.SplitN(rawKey, "_", 2)
    prefix := parts[0]
    
    key, _ := s.store.GetByPrefix(ctx, prefix)
    
    if key.IsRevoked {
        return nil, ErrRevokedAPIKey
    }
    
    if key.ExpiresAt != nil && time.Now().After(*key.ExpiresAt) {
        return nil, ErrExpiredAPIKey
    }
    
    // Constant-time comparison
    hash := sha256.Sum256([]byte(prefix + parts[1]))
    if subtle.ConstantTimeCompare([]byte(hash), []byte(key.KeyHash)) != 1 {
        return nil, ErrInvalidAPIKey
    }
    
    return key, nil
}
```

---

## 📖 Audit Logging

### Auditable Actions

```go
const (
    AuditActionLogin           = "user.login"
    AuditActionLoginFailed     = "user.login_failed"
    AuditActionPasswordChange  = "user.password_change"
    AuditActionOrderCreated    = "order.created"
    AuditActionOrderRefunded   = "order.refunded"
    AuditActionProductUpdated  = "product.updated"
    AuditActionAdminAccess     = "admin.access"
)
```

### Logging Events

```go
func (l *AuditLogger) Log(ctx context.Context, log *AuditLog) error {
    return l.db.Exec(ctx, `
        INSERT INTO audit_logs (
            id, timestamp, action, user_id, resource_type, resource_id,
            ip_address, user_agent, success, old_value, new_value
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
    `, log.ID, log.Timestamp, log.Action, ...)
}

// Usage
auditLogger.Log(ctx, &AuditLog{
    Action:       AuditActionLogin,
    UserID:       &userID,
    IPAddress:    GetClientIP(r),
    UserAgent:    r.UserAgent(),
    Success:      true,
})
```

---

## 🎯 Security Checklist

### Authentication
- [ ] Use bcrypt for password hashing
- [ ] Implement rate limiting on login
- [ ] Use secure session tokens
- [ ] Support 2FA

### Authorization
- [ ] Validate ownership on every request
- [ ] Use role-based access control
- [ ] Implement API key scopes
- [ ] Check permissions server-side

### Input Validation
- [ ] Sanitize all user input
- [ ] Use prepared statements
- [ ] Validate file uploads
- [ ] Limit request body size

### Output Encoding
- [ ] HTML escape output
- [ ] Use Content-Type headers
- [ ] Implement CSP

### Transport
- [ ] Force HTTPS
- [ ] Use TLS 1.3
- [ ] Set secure cookies

---

## 📝 Exercises

1. **Implement 2FA** - Add TOTP authentication

2. **Add IP blocking** - Block suspicious IPs

3. **Create security dashboard** - Show login attempts

4. **Implement CAPTCHA** - Protect forms

---

## 🔜 Next Chapter

In **Chapter 16: File Uploads**, we'll:
- Handle file uploads securely
- Implement image processing
- Store files in S3/MinIO
- Generate thumbnails

---

## 📚 Additional Resources

- [OWASP Cheat Sheets](https://cheatsheetseries.owasp.org/)
- [Go Security Guidelines](https://go.dev/doc/security)
- [Web Security Headers](https://securityheaders.com/)
- [API Security Best Practices](https://owasp.org/www-project-api-security/)

