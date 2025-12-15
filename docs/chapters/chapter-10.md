# Chapter 10: Testing Strategies

> **Branch:** `chapter-10-testing-strategies`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Write unit tests with mocks using testify
- Create integration tests with testcontainers
- Implement HTTP handler tests
- Set up test coverage reporting
- Use table-driven tests for comprehensive coverage

---

## 📚 Prerequisites

- Completed Chapters 1-9
- Understanding of Go testing basics
- Docker installed (for testcontainers)

---

## 🧪 Testing Overview

### Testing Pyramid

```
                    ▲
                   /E2E\          ← Few (Slow, Expensive)
                  /─────\
                 /  UI   \
                /─────────\
               /Integration\      ← Some (Medium)
              /─────────────\
             /     Unit      \    ← Many (Fast, Cheap)
            /─────────────────\

```

### Go Testing Tools

| Tool | Purpose |
|------|---------|
| `testing` | Standard library |
| `testify` | Assertions, mocks, suites |
| `testcontainers` | Database containers |
| `httptest` | HTTP testing |
| `go-cmp` | Deep comparison |

---

## 📖 Unit Testing

### Service Tests with Mocks

```go
// internal/services/user_service_test.go
package services

import (
    "context"
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

// Mock repository
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*models.User), args.Error(1)
}

// Table-driven test
func TestUserService_GetByID(t *testing.T) {
    tests := []struct {
        name          string
        userID        uuid.UUID
        mockSetup     func(*MockUserRepository)
        expectedError error
    }{
        {
            name:   "user found",
            userID: testUserID,
            mockSetup: func(m *MockUserRepository) {
                m.On("GetByID", mock.Anything, testUserID).
                    Return(&models.User{ID: testUserID}, nil)
            },
            expectedError: nil,
        },
        {
            name:   "user not found",
            userID: uuid.New(),
            mockSetup: func(m *MockUserRepository) {
                m.On("GetByID", mock.Anything, mock.Anything).
                    Return(nil, ErrUserNotFound)
            },
            expectedError: ErrUserNotFound,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockRepo := new(MockUserRepository)
            tt.mockSetup(mockRepo)

            service := &UserService{userRepo: mockRepo}
            user, err := service.GetByID(context.Background(), tt.userID)

            if tt.expectedError != nil {
                assert.ErrorIs(t, err, tt.expectedError)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, user)
            }

            mockRepo.AssertExpectations(t)
        })
    }
}
```

### Benchmark Tests

```go
func BenchmarkPasswordHashing(b *testing.B) {
    password := "password123"
    for i := 0; i < b.N; i++ {
        bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    }
}

// Run: go test -bench=. -benchmem
// Output:
// BenchmarkPasswordHashing-8   50   23456789 ns/op   4096 B/op   2 allocs/op
```

---

## 📖 HTTP Handler Tests

### Using httptest

```go
// internal/handlers/user_handler_test.go
package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/go-chi/chi/v5"
    "github.com/stretchr/testify/assert"
)

func TestUserHandler_Register(t *testing.T) {
    tests := []struct {
        name           string
        requestBody    interface{}
        expectedStatus int
    }{
        {
            name: "successful registration",
            requestBody: map[string]string{
                "email":      "test@example.com",
                "password":   "password123",
                "first_name": "John",
                "last_name":  "Doe",
            },
            expectedStatus: http.StatusCreated,
        },
        {
            name: "invalid email",
            requestBody: map[string]string{
                "email":    "invalid-email",
                "password": "password123",
            },
            expectedStatus: http.StatusBadRequest,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup
            body, _ := json.Marshal(tt.requestBody)
            req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
            req.Header.Set("Content-Type", "application/json")
            
            rr := httptest.NewRecorder()

            // Create handler with mocks
            handler := NewUserHandler(mockUserService)
            
            r := chi.NewRouter()
            handler.RegisterRoutes(r)
            r.ServeHTTP(rr, req)

            assert.Equal(t, tt.expectedStatus, rr.Code)
        })
    }
}
```

### Testing Middleware

```go
func TestAuthMiddleware(t *testing.T) {
    tests := []struct {
        name           string
        authHeader     string
        expectedStatus int
    }{
        {"valid token", "Bearer valid.jwt.token", http.StatusOK},
        {"missing token", "", http.StatusUnauthorized},
        {"invalid token", "Bearer invalid", http.StatusUnauthorized},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            req := httptest.NewRequest(http.MethodGet, "/protected", nil)
            if tt.authHeader != "" {
                req.Header.Set("Authorization", tt.authHeader)
            }

            rr := httptest.NewRecorder()
            
            r := chi.NewRouter()
            r.Use(AuthMiddleware(jwtService))
            r.Get("/protected", func(w http.ResponseWriter, r *http.Request) {
                w.WriteHeader(http.StatusOK)
            })

            r.ServeHTTP(rr, req)
            assert.Equal(t, tt.expectedStatus, rr.Code)
        })
    }
}
```

---

## 📖 Integration Tests with Testcontainers

### Setup Test Container

```go
// tests/integration/setup_test.go
package integration

import (
    "context"
    "testing"
    
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

var TestDB *pgxpool.Pool

func TestMain(m *testing.M) {
    ctx := context.Background()

    // Start PostgreSQL container
    req := testcontainers.ContainerRequest{
        Image:        "postgres:15-alpine",
        ExposedPorts: []string{"5432/tcp"},
        Env: map[string]string{
            "POSTGRES_USER":     "test",
            "POSTGRES_PASSWORD": "test",
            "POSTGRES_DB":       "ecommerce_test",
        },
        WaitingFor: wait.ForListeningPort("5432/tcp"),
    }

    container, _ := testcontainers.GenericContainer(ctx, 
        testcontainers.GenericContainerRequest{
            ContainerRequest: req,
            Started:          true,
        })

    // Get connection details
    host, _ := container.Host(ctx)
    port, _ := container.MappedPort(ctx, "5432")

    // Connect
    dsn := fmt.Sprintf("postgres://test:test@%s:%s/ecommerce_test", host, port.Port())
    TestDB, _ = pgxpool.New(ctx, dsn)

    // Run migrations
    runMigrations(TestDB)

    // Run tests
    code := m.Run()

    // Cleanup
    container.Terminate(ctx)
    os.Exit(code)
}
```

### Repository Integration Tests

```go
// tests/integration/user_test.go
func TestUserRepository_Create(t *testing.T) {
    if TestDB == nil {
        t.Skip("Test database not available")
    }

    defer CleanupTable("users")

    ctx := context.Background()
    repo := repository.NewUserRepository(TestDB)

    user := &models.User{
        Email:        "integration@test.com",
        PasswordHash: "$2a$10$xxx",
        FirstName:    "Integration",
        LastName:     "Test",
    }

    err := repo.Create(ctx, user)

    require.NoError(t, err)
    assert.NotEqual(t, uuid.Nil, user.ID)
}

func TestUserRepository_UniqueEmailConstraint(t *testing.T) {
    if TestDB == nil {
        t.Skip("Test database not available")
    }

    defer CleanupTable("users")

    ctx := context.Background()
    repo := repository.NewUserRepository(TestDB)

    // Create first user
    user1 := &models.User{
        Email:        "unique@test.com",
        PasswordHash: "$2a$10$xxx",
        FirstName:    "First",
        LastName:     "User",
    }
    repo.Create(ctx, user1)

    // Try duplicate
    user2 := &models.User{
        Email:        "unique@test.com", // Same email!
        PasswordHash: "$2a$10$xxx",
        FirstName:    "Second",
        LastName:     "User",
    }
    err := repo.Create(ctx, user2)

    assert.Error(t, err)
}
```

---

## 📖 Running Tests

### Commands

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run specific package
go test ./internal/services/...

# Run specific test
go test -run TestUserService_Register ./internal/services/

# Run with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Run benchmarks
go test -bench=. -benchmem ./...

# Run with race detector
go test -race ./...

# Integration tests only
go test -tags=integration ./tests/integration/...
```

### Makefile Targets

```makefile
.PHONY: test test-unit test-integration test-cover

test:
	go test -v ./...

test-unit:
	go test -v -short ./...

test-integration:
	go test -v -tags=integration ./tests/integration/...

test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-race:
	go test -race -short ./...

bench:
	go test -bench=. -benchmem ./...
```

---

## 🎯 Best Practices

### 1. Table-Driven Tests
```go
tests := []struct {
    name     string
    input    Input
    expected Output
    wantErr  bool
}{
    {"case 1", input1, expected1, false},
    {"case 2", input2, expected2, true},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        // ...
    })
}
```

### 2. Test Isolation
```go
func TestXxx(t *testing.T) {
    // Setup
    defer cleanup()  // Always cleanup!
    
    // Test...
}
```

### 3. Use Subtests for Grouping
```go
func TestUserService(t *testing.T) {
    t.Run("Create", func(t *testing.T) { ... })
    t.Run("Update", func(t *testing.T) { ... })
    t.Run("Delete", func(t *testing.T) { ... })
}
```

### 4. Test Error Paths
```go
// Don't just test happy path!
{name: "success", ...},
{name: "not found error", ...},
{name: "validation error", ...},
{name: "database error", ...},
```

---

## 📝 Exercises

1. **Add 80% test coverage** - Cover all services

2. **Implement E2E tests** - Full API flow tests

3. **Add property-based testing** - Use `rapid` library

4. **Create test fixtures** - Reusable test data

---

## 🔜 Next Chapter

In **Chapter 11: Redis Caching**, we'll:
- Implement caching layer
- Cache product listings
- Session storage in Redis
- Cache invalidation strategies

---

## 📚 Additional Resources

- [Go Testing Documentation](https://pkg.go.dev/testing)
- [Testify Library](https://github.com/stretchr/testify)
- [Testcontainers Go](https://golang.testcontainers.org/)
- [Go Test Coverage](https://go.dev/blog/cover)

