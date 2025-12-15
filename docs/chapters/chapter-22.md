# Chapter 22: Product Service

## Learning Objectives

By the end of this chapter, you will:
- Build a complete Product microservice
- Implement both gRPC and REST APIs
- Handle stock management and reservations
- Structure a microservice for maintainability

## Introduction

The Product Service is our first standalone microservice. It manages the product catalog, categories, and inventory.

## Service Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Product Service                          │
├─────────────────────────────────────────────────────────────┤
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐  │
│  │    gRPC      │    │    HTTP      │    │   Events     │  │
│  │   Handler    │    │   Handler    │    │  Publisher   │  │
│  └──────┬───────┘    └──────┬───────┘    └──────┬───────┘  │
│         │                   │                   │          │
│         └──────────┬────────┴───────────────────┘          │
│                    │                                        │
│         ┌──────────▼───────────┐                           │
│         │   Product Service    │                           │
│         │   (Business Logic)   │                           │
│         └──────────┬───────────┘                           │
│                    │                                        │
│         ┌──────────▼───────────┐                           │
│         │  Product Repository  │                           │
│         └──────────┬───────────┘                           │
│                    │                                        │
├────────────────────┼────────────────────────────────────────┤
│         ┌──────────▼───────────┐                           │
│         │     PostgreSQL       │                           │
│         └──────────────────────┘                           │
└─────────────────────────────────────────────────────────────┘
```

## Project Structure

```
services/product/
├── main.go                     # Entry point
├── config/
│   └── config.go               # Configuration
├── server/
│   └── server.go               # Server setup
└── internal/
    ├── repository/
    │   └── product_repository.go
    ├── service/
    │   └── product_service.go
    └── handler/
        ├── grpc_handler.go
        └── http_handler.go
```

## Configuration

```go
type Config struct {
    GRPCPort        int           `mapstructure:"GRPC_PORT"`
    HTTPPort        int           `mapstructure:"HTTP_PORT"`
    ShutdownTimeout time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`
    DatabaseURL     string        `mapstructure:"DATABASE_URL"`
    RedisURL        string        `mapstructure:"REDIS_URL"`
    EnableCache     bool          `mapstructure:"ENABLE_CACHE"`
    EnableMetrics   bool          `mapstructure:"ENABLE_METRICS"`
}
```

## Repository Layer

The repository handles all database operations:

```go
type ProductRepository interface {
    Create(ctx context.Context, product *Product) error
    GetByID(ctx context.Context, id string) (*Product, error)
    GetBySKU(ctx context.Context, sku string) (*Product, error)
    Update(ctx context.Context, product *Product) error
    Delete(ctx context.Context, id string) error
    List(ctx context.Context, filter *ProductFilter) ([]*Product, int, error)
    UpdateStock(ctx context.Context, id string, quantity int, operation string) error
    ReserveStock(ctx context.Context, orderID string, items []StockItem) (string, error)
    ReleaseStock(ctx context.Context, reservationID string) error
}
```

### Stock Reservation

Stock reservation prevents overselling:

```go
func (r *PostgresProductRepository) ReserveStock(ctx context.Context, orderID string, items []StockItem) (string, error) {
    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        return "", err
    }
    defer tx.Rollback()

    reservationID := uuid.New().String()

    // Create reservation
    _, err = tx.ExecContext(ctx,
        "INSERT INTO stock_reservations (id, order_id, status, created_at) VALUES ($1, $2, 'pending', $3)",
        reservationID, orderID, time.Now(),
    )
    if err != nil {
        return "", err
    }

    // Reserve each item with atomic stock decrement
    for _, item := range items {
        result, err := tx.ExecContext(ctx,
            `UPDATE products 
             SET stock_quantity = stock_quantity - $2, updated_at = $3 
             WHERE id = $1 AND stock_quantity >= $2`,
            item.ProductID, item.Quantity, time.Now(),
        )
        if err != nil {
            return "", err
        }

        affected, _ := result.RowsAffected()
        if affected == 0 {
            return "", fmt.Errorf("insufficient stock for product %s", item.ProductID)
        }
    }

    if err := tx.Commit(); err != nil {
        return "", err
    }

    return reservationID, nil
}
```

## Service Layer

Business logic is isolated in the service layer:

```go
type ProductService struct {
    repo   repository.ProductRepository
    logger *slog.Logger
}

func (s *ProductService) CreateProduct(ctx context.Context, input *CreateProductInput) (*repository.Product, error) {
    // Validate input
    if err := s.validateCreateInput(input); err != nil {
        return nil, err
    }

    // Generate URL-friendly slug
    slug := s.generateSlug(input.Name)

    // Check for duplicate SKU
    if input.SKU != "" {
        existing, _ := s.repo.GetBySKU(ctx, input.SKU)
        if existing != nil {
            return nil, fmt.Errorf("product with SKU %s already exists", input.SKU)
        }
    }

    product := &repository.Product{
        Name:          input.Name,
        Slug:          slug,
        SKU:           input.SKU,
        Price:         input.Price,
        StockQuantity: input.StockQuantity,
        Status:        input.Status,
    }

    if err := s.repo.Create(ctx, product); err != nil {
        return nil, fmt.Errorf("failed to create product: %w", err)
    }

    return product, nil
}
```

## gRPC Handler

```go
func (h *GRPCHandler) GetProduct(ctx context.Context, req *GetProductRequest) (*GetProductResponse, error) {
    product, err := h.svc.GetProduct(ctx, req.ID)
    if err != nil {
        return nil, status.Error(codes.NotFound, err.Error())
    }

    return &GetProductResponse{
        Product: productToProto(product),
    }, nil
}

func (h *GRPCHandler) CheckStock(ctx context.Context, req *CheckStockRequest) (*CheckStockResponse, error) {
    items := make([]repository.StockItem, len(req.Items))
    for i, item := range req.Items {
        items[i] = repository.StockItem{
            ProductID: item.ProductID,
            Quantity:  int(item.Quantity),
        }
    }

    available, results, err := h.svc.CheckStock(ctx, &service.CheckStockInput{Items: items})
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }

    return &CheckStockResponse{
        Available: available,
        Results:   toProtoResults(results),
    }, nil
}
```

## HTTP Handler (REST Gateway)

```go
func (h *HTTPHandler) RegisterRoutes(r chi.Router) {
    r.Route("/api/v1/products", func(r chi.Router) {
        r.Get("/", h.ListProducts)
        r.Post("/", h.CreateProduct)
        r.Get("/{id}", h.GetProduct)
        r.Put("/{id}", h.UpdateProduct)
        r.Delete("/{id}", h.DeleteProduct)
        r.Post("/check-stock", h.CheckStock)
        r.Post("/reserve-stock", h.ReserveStock)
        r.Post("/release-stock", h.ReleaseStock)
    })

    r.Get("/health", h.HealthCheck)
    r.Get("/ready", h.ReadinessCheck)
}
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/products | List products with filters |
| POST | /api/v1/products | Create a new product |
| GET | /api/v1/products/{id} | Get product by ID |
| PUT | /api/v1/products/{id} | Update a product |
| DELETE | /api/v1/products/{id} | Delete a product |
| POST | /api/v1/products/check-stock | Check stock availability |
| POST | /api/v1/products/reserve-stock | Reserve stock for order |
| POST | /api/v1/products/release-stock | Release reserved stock |

## Running the Service

```bash
# Start dependencies
docker compose up -d postgres

# Run the service
cd services/product
go run main.go

# gRPC server: localhost:50051
# HTTP server: localhost:8081
```

## Testing the API

```bash
# Create a product
curl -X POST http://localhost:8081/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Wireless Headphones",
    "description": "Premium wireless headphones with noise cancellation",
    "sku": "WH-001",
    "price": "199.99",
    "stock_quantity": 100,
    "status": "active"
  }'

# List products
curl http://localhost:8081/api/v1/products

# Check stock
curl -X POST http://localhost:8081/api/v1/products/check-stock \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "xxx", "quantity": 5}
    ]
  }'
```

## Exercises

1. **Add caching**: Implement Redis caching for product retrieval
2. **Add search**: Integrate Elasticsearch for product search
3. **Event publishing**: Publish events when products are created/updated
4. **Add categories**: Implement category management

## Summary

In this chapter, we built a complete Product microservice with:
- Clean layered architecture (handler → service → repository)
- Both gRPC and REST API interfaces
- Stock management with atomic reservations
- Comprehensive CRUD operations

## Next Steps

In Chapter 23, we'll build the Order Service that orchestrates the checkout process and integrates with the Product Service for stock management.

