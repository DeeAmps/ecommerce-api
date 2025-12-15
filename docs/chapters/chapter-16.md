# Chapter 16: Domain-Driven Design Principles

> **Branch:** `chapter-16-ddd-principles`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Understand DDD core concepts
- Implement aggregate roots
- Create value objects
- Use domain events
- Design bounded contexts

---

## 📚 Prerequisites

- Completed Chapters 1-15
- Understanding of OOP principles
- Familiarity with business logic patterns

---

## 🏗️ DDD Overview

### Why DDD?

| Without DDD | With DDD |
|-------------|----------|
| Anemic models | Rich domain models |
| Logic scattered in services | Logic in entities |
| Tight coupling | Bounded contexts |
| Database-driven design | Domain-driven design |

### Core Concepts

```
┌─────────────────────────────────────────────────────────────┐
│                    DDD Building Blocks                       │
│                                                              │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ ENTITIES                                                 ││
│  │ - Have unique identity                                   ││
│  │ - Mutable state                                          ││
│  │ - Lifecycle matters                                      ││
│  └─────────────────────────────────────────────────────────┘│
│                                                              │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ VALUE OBJECTS                                            ││
│  │ - No identity                                            ││
│  │ - Immutable                                              ││
│  │ - Equality by attributes                                 ││
│  └─────────────────────────────────────────────────────────┘│
│                                                              │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ AGGREGATES                                               ││
│  │ - Cluster of entities                                    ││
│  │ - Has aggregate root                                     ││
│  │ - Transaction boundary                                   ││
│  └─────────────────────────────────────────────────────────┘│
│                                                              │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ DOMAIN EVENTS                                            ││
│  │ - Something that happened                                ││
│  │ - Past tense naming                                      ││
│  │ - Immutable records                                      ││
│  └─────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 Aggregate Roots

### User Aggregate

```go
// User is the aggregate root
type User struct {
    id           uuid.UUID
    email        Email      // Value object
    passwordHash string
    firstName    string
    lastName     string
    phone        *Phone     // Value object
    role         UserRole
    status       UserStatus
    createdAt    time.Time
    updatedAt    time.Time
    events       []DomainEvent
}

// Factory method with validation
func NewUser(email, password, firstName, lastName string) (*User, error) {
    e, err := NewEmail(email)  // Value object validates
    if err != nil {
        return nil, err
    }

    if len(password) < 8 {
        return nil, ErrInvalidPassword
    }

    hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

    user := &User{
        id:           uuid.New(),
        email:        e,
        passwordHash: string(hash),
        firstName:    firstName,
        status:       UserStatusActive,
        events:       make([]DomainEvent, 0),
    }

    // Emit domain event
    user.AddEvent(UserCreatedEvent{UserID: user.id, Email: e.String()})

    return user, nil
}
```

### Encapsulation

```go
// Private fields with getters
func (u *User) ID() uuid.UUID { return u.id }
func (u *User) Email() Email  { return u.email }

// Business methods that enforce invariants
func (u *User) ChangePassword(current, new string) error {
    if !u.VerifyPassword(current) {
        return errors.New("current password incorrect")
    }
    if len(new) < 8 {
        return ErrInvalidPassword
    }
    
    hash, _ := bcrypt.GenerateFromPassword([]byte(new), bcrypt.DefaultCost)
    u.passwordHash = string(hash)
    u.updatedAt = time.Now()
    
    u.AddEvent(PasswordChangedEvent{UserID: u.id})
    return nil
}
```

---

## 📖 Value Objects

### Email Value Object

```go
type Email struct {
    value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func NewEmail(email string) (Email, error) {
    email = strings.ToLower(strings.TrimSpace(email))
    if !emailRegex.MatchString(email) {
        return Email{}, ErrInvalidEmail
    }
    return Email{value: email}, nil
}

func (e Email) String() string { return e.value }
func (e Email) Equals(other Email) bool { return e.value == other.value }
```

### Money Value Object

```go
type Money struct {
    amount   decimal.Decimal
    currency string
}

func NewMoney(amount decimal.Decimal, currency string) (Money, error) {
    if amount.LessThan(decimal.Zero) {
        return Money{}, ErrInvalidPrice
    }
    return Money{amount: amount, currency: currency}, nil
}

func (m Money) Add(other Money) Money {
    return Money{amount: m.amount.Add(other.amount), currency: m.currency}
}

func (m Money) Multiply(quantity int) Money {
    return Money{amount: m.amount.Mul(decimal.NewFromInt(int64(quantity))), currency: m.currency}
}
```

---

## 📖 Domain Events

### Event Definition

```go
type DomainEvent interface {
    EventName() string
    OccurredAt() time.Time
    AggregateID() uuid.UUID
}

type UserCreatedEvent struct {
    UserID    uuid.UUID
    Email     string
    CreatedAt time.Time
}

func (e UserCreatedEvent) EventName() string      { return "user.created" }
func (e UserCreatedEvent) OccurredAt() time.Time  { return e.CreatedAt }
func (e UserCreatedEvent) AggregateID() uuid.UUID { return e.UserID }
```

### Collecting Events

```go
// In aggregate root
func (u *User) AddEvent(event DomainEvent) {
    u.events = append(u.events, event)
}

// Return and clear events (for publishing)
func (u *User) Events() []DomainEvent {
    events := u.events
    u.events = make([]DomainEvent, 0)
    return events
}

// In repository/service after save
func (s *UserService) CreateUser(ctx context.Context, ...) (*User, error) {
    user, err := NewUser(email, password, firstName, lastName)
    if err != nil {
        return nil, err
    }
    
    if err := s.repo.Save(ctx, user); err != nil {
        return nil, err
    }
    
    // Publish domain events
    for _, event := range user.Events() {
        s.eventPublisher.Publish(ctx, event)
    }
    
    return user, nil
}
```

---

## 📖 Order Aggregate

### Complex Aggregate Example

```go
type Order struct {
    id              uuid.UUID
    orderNumber     string
    userID          uuid.UUID
    items           []OrderItem  // Child entities
    subtotal        Money
    tax             Money
    total           Money
    status          OrderStatus
    shippingAddress *Address     // Value object
    events          []DomainEvent
}

// Invariant: Order must have at least one item
func NewOrder(userID uuid.UUID, items []OrderItem, address *Address) (*Order, error) {
    if len(items) == 0 {
        return nil, ErrEmptyOrder
    }
    if address == nil {
        return nil, ErrNoShippingAddress
    }
    
    order := &Order{
        id:              uuid.New(),
        orderNumber:     generateOrderNumber(),
        userID:          userID,
        items:           items,
        shippingAddress: address,
        status:          OrderStatusPending,
    }
    
    order.calculateTotals()
    order.AddEvent(OrderCreatedEvent{...})
    
    return order, nil
}
```

### State Transitions

```go
// Valid transitions
func (o *Order) CanTransitionTo(newStatus OrderStatus) bool {
    transitions := map[OrderStatus][]OrderStatus{
        OrderStatusPending:    {OrderStatusConfirmed, OrderStatusCancelled},
        OrderStatusConfirmed:  {OrderStatusPaid, OrderStatusCancelled},
        OrderStatusPaid:       {OrderStatusProcessing, OrderStatusRefunded},
        OrderStatusProcessing: {OrderStatusShipped},
        OrderStatusShipped:    {OrderStatusDelivered},
    }
    
    allowed := transitions[o.status]
    for _, s := range allowed {
        if s == newStatus {
            return true
        }
    }
    return false
}

func (o *Order) Ship(trackingNumber string) error {
    if !o.CanTransitionTo(OrderStatusShipped) {
        return ErrInvalidTransition
    }
    
    o.status = OrderStatusShipped
    o.AddEvent(OrderShippedEvent{...})
    return nil
}
```

---

## 🎯 Design Guidelines

### 1. Aggregate Design Rules

- Keep aggregates small
- Reference other aggregates by ID
- One transaction per aggregate
- Eventual consistency between aggregates

### 2. Value Object Rules

- Immutable
- No identity
- Self-validating
- Replace whole objects, don't modify

### 3. Repository Rules

- One repository per aggregate root
- Repository interface in domain layer
- Implementation in infrastructure layer

---

## 📝 Exercises

1. **Create Address value object** - With validation

2. **Add product aggregate** - With inventory management

3. **Implement cart aggregate** - With item management

4. **Design review aggregate** - With rating value object

---

## 🔜 Next Chapter

In **Chapter 17: Modular Architecture**, we'll:
- Create module boundaries
- Implement dependency injection
- Add feature flags
- Design inter-module communication

---

## 📚 Additional Resources

- [Domain-Driven Design](https://www.domainlanguage.com/ddd/)
- [Implementing DDD](https://www.amazon.com/Implementing-Domain-Driven-Design-Vaughn-Vernon/dp/0321834577)
- [DDD in Go](https://threedots.tech/post/ddd-lite-in-go-introduction/)

