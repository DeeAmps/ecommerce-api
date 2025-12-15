# Chapter 3: Building Your First REST API

> **Branch:** `chapter-03-rest-api-basics`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Understand RESTful API design principles
- Build CRUD endpoints for users
- Implement proper request/response handling
- Handle errors consistently across the API
- Add pagination and filtering to list endpoints

---

## 📚 Prerequisites

- Completed Chapter 1 and 2
- Docker services running
- Database migrations applied

---

## 🌐 RESTful API Design Principles

### What is REST?

REST (Representational State Transfer) is an architectural style for designing networked applications. Key principles:

1. **Stateless**: Each request contains all information needed
2. **Resource-Based**: URLs represent resources, not actions
3. **HTTP Methods**: Use standard methods for operations
4. **Uniform Interface**: Consistent URL structure

### HTTP Methods

| Method | Usage | Example |
|--------|-------|---------|
| GET | Retrieve resources | `GET /users/123` |
| POST | Create resource | `POST /users` |
| PUT | Update entire resource | `PUT /users/123` |
| PATCH | Partial update | `PATCH /users/123` |
| DELETE | Remove resource | `DELETE /users/123` |

### URL Structure

```
Good:
GET  /api/v1/users          # List users
GET  /api/v1/users/123      # Get user by ID
POST /api/v1/users          # Create user
PUT  /api/v1/users/123      # Update user
DELETE /api/v1/users/123    # Delete user

Bad:
GET  /api/v1/getUsers
POST /api/v1/createUser
GET  /api/v1/user/delete/123
```

---

## 📖 Step-by-Step Tutorial

### Step 1: Project Structure for Handlers

```
internal/
├── handlers/           # HTTP request handlers
│   ├── user_handler.go
│   ├── product_handler.go
│   └── health_handler.go
├── services/           # Business logic
│   ├── user_service.go
│   └── product_service.go
├── repository/         # Data access
│   ├── user_repository.go
│   └── product_repository.go
└── utils/              # Utilities
    ├── response.go
    └── validator.go
```

### Step 2: Understanding the Handler Pattern

```go
// Handler structure
type UserHandler struct {
    userService *services.UserService
}

// Constructor with dependency injection
func NewUserHandler(userService *services.UserService) *UserHandler {
    return &UserHandler{userService: userService}
}

// Route registration
func (h *UserHandler) RegisterRoutes(r chi.Router) {
    r.Route("/users", func(r chi.Router) {
        r.Get("/", h.List)
        r.Post("/", h.Create)
        r.Get("/{id}", h.GetByID)
        r.Put("/{id}", h.Update)
        r.Delete("/{id}", h.Delete)
    })
}
```

### Step 3: Request Handling Pattern

```go
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    // 1. Extract URL parameters
    idStr := chi.URLParam(r, "id")
    id, err := uuid.Parse(idStr)
    if err != nil {
        utils.RespondError(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
        return
    }

    // 2. Call service layer
    user, err := h.userService.GetByID(r.Context(), id)
    if err != nil {
        // 3. Handle errors appropriately
        if errors.Is(err, services.ErrUserNotFound) {
            utils.RespondError(w, http.StatusNotFound, "NOT_FOUND", "User not found")
            return
        }
        utils.RespondInternalError(w, err)
        return
    }

    // 4. Return response
    utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(user.ToResponse()))
}
```

### Step 4: Standardized Response Format

All API responses follow a consistent structure:

**Success Response:**
```json
{
    "success": true,
    "data": {
        "id": "uuid",
        "email": "user@example.com",
        "first_name": "John",
        "last_name": "Doe"
    }
}
```

**Error Response:**
```json
{
    "success": false,
    "error": {
        "code": "VALIDATION_ERROR",
        "message": "Validation failed",
        "details": {
            "email": "Invalid email format",
            "password": "Must be at least 8 characters"
        }
    }
}
```

**Paginated Response:**
```json
{
    "success": true,
    "data": {
        "data": [...],
        "pagination": {
            "page": 1,
            "page_size": 20,
            "total": 150
        }
    }
}
```

### Step 5: Implementing Pagination

```go
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
    // Parse pagination from query params
    pagination := models.DefaultPagination()
    
    if pageStr := r.URL.Query().Get("page"); pageStr != "" {
        if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
            pagination.Page = page
        }
    }
    
    if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
        if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
            // Limit max page size to prevent abuse
            if pageSize > 0 && pageSize <= 100 {
                pagination.PageSize = pageSize
            }
        }
    }
    
    users, err := h.userService.List(r.Context(), pagination)
    if err != nil {
        utils.RespondInternalError(w, err)
        return
    }
    
    utils.RespondJSON(w, http.StatusOK, models.NewSuccessResponse(
        models.NewPaginatedResponse(users, pagination),
    ))
}
```

---

## 🔧 Complete User Endpoints

### Register User

```bash
POST /api/v1/users/register
Content-Type: application/json

{
    "email": "john@example.com",
    "password": "SecurePass123!",
    "first_name": "John",
    "last_name": "Doe"
}

# Response: 201 Created
{
    "success": true,
    "data": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "email": "john@example.com",
        "first_name": "John",
        "last_name": "Doe",
        "role": "customer",
        "email_verified": false,
        "is_active": true,
        "created_at": "2024-01-15T10:30:00Z"
    }
}
```

### Login

```bash
POST /api/v1/users/login
Content-Type: application/json

{
    "email": "john@example.com",
    "password": "SecurePass123!"
}

# Response: 200 OK
{
    "success": true,
    "data": {
        "user": {...},
        "access_token": "eyJhbGciOiJIUzI1NiIs...",
        "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
        "expires_in": 900
    }
}
```

### Get User

```bash
GET /api/v1/users/550e8400-e29b-41d4-a716-446655440000

# Response: 200 OK
{
    "success": true,
    "data": {...}
}
```

### Update User

```bash
PUT /api/v1/users/550e8400-e29b-41d4-a716-446655440000
Content-Type: application/json

{
    "first_name": "Johnny",
    "phone": "+1234567890"
}
```

### List Users (Paginated)

```bash
GET /api/v1/users?page=1&page_size=10

# Response: 200 OK
{
    "success": true,
    "data": {
        "data": [...],
        "pagination": {
            "page": 1,
            "page_size": 10,
            "total": 42
        }
    }
}
```

---

## 🏛️ Layered Architecture

```
HTTP Request
     │
     ▼
┌─────────────┐
│   Handler   │  ← Parse request, validate input
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Service   │  ← Business logic
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Repository  │  ← Data access
└──────┬──────┘
       │
       ▼
  Database
```

**Benefits:**
- Separation of concerns
- Easier testing (mock each layer)
- Reusable business logic
- Cleaner code organization

---

## ✅ Testing Your Endpoints

### Using curl

```bash
# Register
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Test1234!","first_name":"Test","last_name":"User"}'

# Login
curl -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"Test1234!"}'
```

### Using httpie

```bash
# Register
http POST :8080/api/v1/users/register \
  email=test@example.com \
  password=Test1234! \
  first_name=Test \
  last_name=User

# Login
http POST :8080/api/v1/users/login \
  email=test@example.com \
  password=Test1234!
```

---

## 📝 Exercises

1. **Add filtering** to the users list endpoint (filter by role, is_active)

2. **Implement sorting** options (sort by created_at, email)

3. **Add a search endpoint** that finds users by name or email

4. **Create a bulk delete** endpoint for admin users

---

## 🔜 Next Chapter

In **Chapter 4: User Management & Authentication**, we'll:
- Implement JWT authentication
- Create access and refresh tokens
- Add authentication middleware
- Protect routes based on user roles

---

## 📚 Additional Resources

- [REST API Design Best Practices](https://restfulapi.net/)
- [HTTP Status Codes](https://httpstatuses.com/)
- [Chi Router Documentation](https://github.com/go-chi/chi)
- [JSON API Specification](https://jsonapi.org/)

