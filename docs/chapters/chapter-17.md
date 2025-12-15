# Chapter 17: Modular Architecture

> **Branch:** `chapter-17-modular-architecture`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Create self-contained modules
- Implement dependency injection
- Use feature flags for gradual rollouts
- Design module communication patterns

---

## 📚 Prerequisites

- Completed Chapter 16 (DDD)
- Understanding of SOLID principles
- Familiarity with Go interfaces

---

## 🏗️ Module Structure

### What is a Module?

A module is a self-contained unit of functionality with:
- Clear boundaries
- Own data access
- Own business logic
- Public API for other modules

```
┌─────────────────────────────────────────────────────────────┐
│                    Module Structure                          │
│                                                              │
│  internal/modules/user/                                     │
│  ├── module.go      # Module initialization & public API    │
│  ├── repository.go  # Data access                          │
│  ├── service.go     # Business logic                       │
│  ├── handler.go     # HTTP handlers                        │
│  └── dto.go         # Data transfer objects                │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### Module Definition

```go
// module.go
type Module struct {
    repository *Repository
    service    *Service
    handler    *Handler
    logger     *Logger
}

func NewModule(cfg *Config) *Module {
    repo := NewRepository(cfg.DB)
    service := NewService(repo, cfg.Logger)
    handler := NewHandler(service, cfg.Logger)
    
    return &Module{
        repository: repo,
        service:    service,
        handler:    handler,
    }
}

// Public API
func (m *Module) RegisterRoutes(r chi.Router) {
    m.handler.RegisterRoutes(r)
}

// Inter-module communication
func (m *Module) GetUserByID(ctx context.Context, userID string) (*UserDTO, error) {
    return m.service.GetUserByID(ctx, userID)
}
```

---

## 📖 Dependency Injection

### Container Pattern

```go
// di/container.go
type Container struct {
    Config  *config.Config
    Logger  *Logger
    Metrics *Metrics
    DB      *pgxpool.Pool
    Redis   *redis.Client
    
    // Modules
    UserModule    *user.Module
    ProductModule *product.Module
    OrderModule   *order.Module
    
    // Health checker
    HealthChecker *HealthChecker
}

func NewContainer(cfg *config.Config, db *pgxpool.Pool, redis *redis.Client) *Container {
    logger := NewLogger(&cfg.Logging)
    metrics := NewMetrics("ecommerce")
    
    // Create modules with dependencies
    userModule := user.NewModule(&user.Config{
        DB:     db,
        Logger: logger,
    })
    
    productModule := product.NewModule(&product.Config{
        DB:     db,
        Logger: logger,
        Cache:  cache,
    })
    
    return &Container{
        Config:        cfg,
        Logger:        logger,
        UserModule:    userModule,
        ProductModule: productModule,
    }
}
```

### Using the Container

```go
// main.go
func main() {
    cfg := config.Load()
    db := database.Connect(cfg.Database)
    redis := cache.Connect(cfg.Redis)
    
    container := di.NewContainer(cfg, db, redis)
    defer container.Close()
    
    r := chi.NewRouter()
    
    // Register module routes
    container.UserModule.RegisterRoutes(r)
    container.ProductModule.RegisterRoutes(r)
    container.OrderModule.RegisterRoutes(r)
    
    http.ListenAndServe(":8080", r)
}
```

---

## 📖 Feature Flags

### Flag Structure

```go
type Flag struct {
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Enabled     bool      `json:"enabled"`
    Percentage  int       `json:"percentage"` // 0-100 for gradual rollout
    UserIDs     []string  `json:"user_ids"`   // Specific users
    Rules       []Rule    `json:"rules"`      // Advanced rules
}

type Rule struct {
    Attribute string   `json:"attribute"` // e.g., "role", "country"
    Operator  string   `json:"operator"`  // e.g., "equals", "in"
    Values    []string `json:"values"`
}
```

### Checking Feature Flags

```go
// Simple check
if fm.Enabled(ctx, "new_checkout_flow") {
    // Use new checkout
} else {
    // Use old checkout
}

// User-specific check
userCtx := features.NewUserContext(userID, "premium")
if fm.IsEnabled(ctx, "beta_features", userCtx) {
    // Show beta features
}

// Percentage rollout
flag := &Flag{
    Name:       "new_search",
    Enabled:    true,
    Percentage: 10, // 10% of users
}
```

### Gradual Rollout

```go
func (fm *FlagManager) IsEnabled(ctx context.Context, name string, userCtx *UserContext) bool {
    flag, ok := fm.GetFlag(ctx, name)
    if !ok || !flag.Enabled {
        return false
    }
    
    // Percentage rollout with consistent hashing
    if flag.Percentage > 0 && flag.Percentage < 100 {
        hash := hashUserID(userCtx.UserID)
        return hash % 100 < flag.Percentage
    }
    
    return true
}

// Consistent hashing ensures same user always gets same result
func hashUserID(userID string) int {
    hash := 0
    for _, c := range userID {
        hash = 31*hash + int(c)
    }
    return abs(hash)
}
```

---

## 📖 Inter-Module Communication

### Using Public APIs

```go
// Order module needs user data
type OrderService struct {
    repo       *OrderRepository
    userModule *user.Module  // Dependency on user module
}

func (s *OrderService) CreateOrder(ctx context.Context, userID string, items []Item) (*Order, error) {
    // Get user from user module
    user, err := s.userModule.GetUserByID(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // Use user data
    order := &Order{
        UserID:    userID,
        UserEmail: user.Email,
        Items:     items,
    }
    
    return s.repo.Create(ctx, order)
}
```

### Event-Based Communication

```go
// Publish event in user module
func (s *UserService) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserDTO, error) {
    user, err := s.repo.Create(ctx, user)
    if err != nil {
        return nil, err
    }
    
    // Publish event for other modules
    s.eventBus.Publish(ctx, UserCreatedEvent{
        UserID: user.ID,
        Email:  user.Email,
    })
    
    return toDTO(user), nil
}

// Subscribe in notification module
func (m *NotificationModule) Init() {
    m.eventBus.Subscribe("user.created", func(event UserCreatedEvent) {
        m.SendWelcomeEmail(event.Email)
    })
}
```

---

## 🎯 Module Design Guidelines

### 1. Clear Boundaries
- Each module owns its data
- No direct database access across modules
- Use public APIs for communication

### 2. Single Responsibility
- Each module handles one domain
- Avoid mixing concerns

### 3. Loose Coupling
- Depend on interfaces, not implementations
- Use events for async communication

### 4. High Cohesion
- Related functionality together
- Clear public API surface

---

## 📝 Exercises

1. **Create product module** - With own repository/service/handler

2. **Add order module** - With inter-module communication

3. **Implement feature flag dashboard** - CRUD for flags

4. **Add A/B testing** - Track conversions per variant

---

## 🔜 Next Chapter

In **Chapter 18: Event-Driven Architecture**, we'll:
- Set up event bus with RabbitMQ
- Implement event handlers
- Create saga patterns for distributed transactions
- Add event sourcing

---

## 📚 Additional Resources

- [Clean Architecture in Go](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Feature Flags Best Practices](https://launchdarkly.com/blog/feature-flag-best-practices/)
- [Dependency Injection in Go](https://blog.drewolson.org/dependency-injection-in-go)

