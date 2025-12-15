# Security Hardening Guide

## Chapter 30: Production Best Practices

---

## 1. Application Security

### Input Validation
```go
// Always validate and sanitize input
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
    var input CreateUserInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }
    
    // Validate with strict rules
    if err := validator.Validate(input); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    // Sanitize strings
    input.Name = sanitize.String(input.Name)
    input.Email = sanitize.Email(input.Email)
}
```

### SQL Injection Prevention
```go
// NEVER do this
query := fmt.Sprintf("SELECT * FROM users WHERE id = '%s'", userID)

// ALWAYS use parameterized queries
query := "SELECT * FROM users WHERE id = $1"
row := db.QueryRow(ctx, query, userID)
```

### XSS Prevention
```go
// Escape HTML in output
import "html"

func sanitizeOutput(input string) string {
    return html.EscapeString(input)
}

// Use Content-Type headers
w.Header().Set("Content-Type", "application/json")
w.Header().Set("X-Content-Type-Options", "nosniff")
```

---

## 2. Authentication & Authorization

### JWT Best Practices
```go
// Short-lived access tokens
ACCESS_TOKEN_EXPIRY=15m
REFRESH_TOKEN_EXPIRY=7d

// Use strong signing keys (256+ bits)
JWT_SECRET="minimum-32-character-random-string-here"

// Validate all claims
func validateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, 
        func(t *jwt.Token) (interface{}, error) {
            // Verify signing method
            if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method")
            }
            return []byte(os.Getenv("JWT_SECRET")), nil
        })
    
    if err != nil {
        return nil, err
    }
    
    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, fmt.Errorf("invalid token")
    }
    
    // Verify expiry, issuer, audience
    if claims.ExpiresAt.Time.Before(time.Now()) {
        return nil, fmt.Errorf("token expired")
    }
    
    return claims, nil
}
```

### Password Security
```go
// Use bcrypt with appropriate cost
import "golang.org/x/crypto/bcrypt"

const bcryptCost = 12

func hashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
    return string(bytes), err
}

func checkPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

### Rate Limiting
```go
// Per-user rate limiting
limiter := rate.NewLimiter(rate.Limit(100), 200) // 100 req/sec, burst 200

// Per-endpoint limits
var limits = map[string]rate.Limit{
    "/api/v1/auth/login":    rate.Limit(5),   // 5 req/sec
    "/api/v1/auth/register": rate.Limit(2),   // 2 req/sec
    "/api/v1/orders":        rate.Limit(50),  // 50 req/sec
}
```

---

## 3. Network Security

### TLS Configuration
```yaml
# Nginx TLS settings
ssl_protocols TLSv1.2 TLSv1.3;
ssl_prefer_server_ciphers on;
ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256;
ssl_session_timeout 1d;
ssl_session_cache shared:SSL:50m;
ssl_stapling on;
ssl_stapling_verify on;
```

### Security Headers
```go
func securityHeaders(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
        w.Header().Set("Content-Security-Policy", "default-src 'self'")
        w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        next.ServeHTTP(w, r)
    })
}
```

### CORS Configuration
```go
cors := cors.New(cors.Options{
    AllowedOrigins:   []string{"https://store.example.com"},
    AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
    AllowedHeaders:   []string{"Authorization", "Content-Type"},
    ExposedHeaders:   []string{"X-Request-ID"},
    AllowCredentials: true,
    MaxAge:           300,
})
```

---

## 4. Kubernetes Security

### Pod Security
```yaml
apiVersion: v1
kind: Pod
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 1001
    fsGroup: 1001
  containers:
    - name: api
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities:
          drop: ["ALL"]
      resources:
        limits:
          cpu: "500m"
          memory: "512Mi"
```

### Network Policies
```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: api-network-policy
  namespace: ecommerce
spec:
  podSelector:
    matchLabels:
      app: api
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: ingress-nginx
      ports:
        - protocol: TCP
          port: 8080
  egress:
    - to:
        - podSelector:
            matchLabels:
              app: postgres
      ports:
        - protocol: TCP
          port: 5432
    - to:
        - podSelector:
            matchLabels:
              app: redis
      ports:
        - protocol: TCP
          port: 6379
```

### RBAC
```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: api-role
  namespace: ecommerce
rules:
  - apiGroups: [""]
    resources: ["configmaps", "secrets"]
    verbs: ["get"]
  - apiGroups: [""]
    resources: ["pods"]
    verbs: ["get", "list"]
```

---

## 5. Secrets Management

### Environment Variables
```bash
# NEVER commit secrets
# Use Kubernetes secrets or external secret manager

# Bad
export DB_PASSWORD="mypassword123"

# Good - use secret refs
env:
  - name: DB_PASSWORD
    valueFrom:
      secretKeyRef:
        name: db-secrets
        key: password
```

### Secret Rotation
```bash
# Rotate secrets regularly
# 1. Update secret in secret manager
# 2. Update Kubernetes secret
kubectl create secret generic db-secrets \
  --from-literal=password=$NEW_PASSWORD \
  --dry-run=client -o yaml | kubectl apply -f -

# 3. Restart pods to pick up new secret
kubectl rollout restart deployment/api -n ecommerce
```

### External Secret Managers
```yaml
# External Secrets Operator example
apiVersion: external-secrets.io/v1beta1
kind: ExternalSecret
metadata:
  name: db-secrets
spec:
  refreshInterval: 1h
  secretStoreRef:
    kind: ClusterSecretStore
    name: vault-backend
  target:
    name: db-secrets
  data:
    - secretKey: password
      remoteRef:
        key: ecommerce/database
        property: password
```

---

## 6. Audit Logging

### Audit Events
```go
type AuditEvent struct {
    Timestamp   time.Time `json:"timestamp"`
    UserID      string    `json:"user_id"`
    Action      string    `json:"action"`
    Resource    string    `json:"resource"`
    ResourceID  string    `json:"resource_id"`
    IPAddress   string    `json:"ip_address"`
    UserAgent   string    `json:"user_agent"`
    Status      string    `json:"status"`
    Details     any       `json:"details,omitempty"`
}

func logAuditEvent(ctx context.Context, event AuditEvent) {
    // Log to structured logger
    logger.Info("audit_event",
        zap.Time("timestamp", event.Timestamp),
        zap.String("user_id", event.UserID),
        zap.String("action", event.Action),
        zap.String("resource", event.Resource),
        zap.String("status", event.Status),
    )
    
    // Store in audit database
    auditRepo.Create(ctx, event)
}
```

### What to Audit
- Authentication attempts (success/failure)
- Authorization failures
- Data access (read/write)
- Administrative actions
- Configuration changes
- API key usage

---

## 7. Security Checklist

### Application
- [ ] Input validation on all endpoints
- [ ] Parameterized SQL queries
- [ ] Output encoding/escaping
- [ ] Rate limiting enabled
- [ ] CORS configured restrictively
- [ ] Security headers set

### Authentication
- [ ] Strong password requirements
- [ ] Account lockout after failures
- [ ] JWT tokens with short expiry
- [ ] Refresh token rotation
- [ ] MFA for admin accounts

### Infrastructure
- [ ] TLS 1.2+ only
- [ ] Containers run as non-root
- [ ] Read-only root filesystem
- [ ] Network policies applied
- [ ] RBAC configured
- [ ] Secrets encrypted at rest

### Monitoring
- [ ] Failed auth attempts logged
- [ ] Unusual activity detection
- [ ] Security alerts configured
- [ ] Audit logs retained 90+ days

---

## 8. Vulnerability Management

### Regular Scanning
```bash
# Scan Go dependencies
govulncheck ./...

# Scan container images
trivy image go-ecommerce-api:latest

# Scan Kubernetes manifests
checkov -d deployments/kubernetes/
```

### Dependency Updates
```yaml
# Dependabot for automated updates
version: 2
updates:
  - package-ecosystem: "gomod"
    directory: "/"
    schedule:
      interval: "weekly"
    open-pull-requests-limit: 10
```

### Incident Response
1. **Detect** - Monitor alerts and logs
2. **Contain** - Isolate affected systems
3. **Eradicate** - Remove threat
4. **Recover** - Restore normal operations
5. **Learn** - Post-incident review

