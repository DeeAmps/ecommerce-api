# Chapter 6: Product Catalog

> **Branch:** `chapter-06-product-catalog`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Build complete CRUD operations for products
- Implement product categories and relationships
- Handle product images and variants
- Add advanced filtering and search
- Manage inventory and stock

---

## 📚 Prerequisites

- Completed Chapters 1-5
- Database migrations applied
- Understanding of REST API patterns

---

## 🛒 Product Management Overview

### Product Entity Relationships

```
┌──────────────┐     ┌──────────────┐
│   Product    │────▶│   Category   │
└──────────────┘     └──────────────┘
       │
       ├─────────────┐
       │             │
       ▼             ▼
┌──────────────┐  ┌──────────────┐
│    Image     │  │     Tag      │
└──────────────┘  └──────────────┘
```

### Key Features

| Feature | Description |
|---------|-------------|
| CRUD Operations | Create, Read, Update, Delete products |
| Categorization | Hierarchical categories |
| Images | Multiple images per product |
| Inventory | Stock tracking with low-stock alerts |
| Search | Full-text search capabilities |
| Filtering | By category, price, status, stock |

---

## 📖 API Endpoints

### Public Endpoints

```bash
# List products with filters
GET /api/v1/products?page=1&page_size=20&category_id=xxx&status=active

# Get single product
GET /api/v1/products/{id-or-slug}

# Get featured products
GET /api/v1/products/featured?limit=10

# Get products by category
GET /api/v1/products/category/{categoryId}

# Search products
GET /api/v1/products/search?q=keyword
```

### Admin Endpoints (Protected)

```bash
# Create product
POST /api/v1/products

# Update product
PUT /api/v1/products/{id}

# Delete product
DELETE /api/v1/products/{id}

# Add product image
POST /api/v1/products/{id}/images

# Delete product image
DELETE /api/v1/products/{id}/images/{imageId}

# Update stock
PATCH /api/v1/products/{id}/stock
```

---

## 🔧 Implementation Details

### Product Service Architecture

```go
// Layered architecture
ProductHandler
    ↓
ProductService (business logic)
    ↓
ProductRepository (data access)
    ↓
PostgreSQL
```

### Slug Generation

```go
func generateSlug(name string) string {
    slug := strings.ToLower(name)
    slug = strings.ReplaceAll(slug, " ", "-")
    // Remove special characters
    reg := regexp.MustCompile(`[^a-z0-9\-]`)
    slug = reg.ReplaceAllString(slug, "")
    return slug
}

// "iPhone 15 Pro Max" → "iphone-15-pro-max"
```

### Price Handling

```go
// Always use decimal.Decimal for money
// NEVER use float64!
import "github.com/shopspring/decimal"

type Product struct {
    Price          decimal.Decimal  `json:"price"`
    CompareAtPrice *decimal.Decimal `json:"compare_at_price"`
}
```

### Stock Management

```go
// Check stock before cart operations
func (s *ProductService) CheckStock(ctx context.Context, productID uuid.UUID, quantity int) (bool, error) {
    available, err := s.productRepo.CheckStock(ctx, productID, quantity)
    if err != nil {
        return false, err
    }
    return available, nil
}

// Decrement stock atomically
func (r *ProductRepository) DecrementStock(ctx context.Context, id uuid.UUID, amount int) error {
    query := `
        UPDATE products
        SET stock_quantity = stock_quantity - $1
        WHERE id = $2 AND stock_quantity >= $1
    `
    result, err := r.db.Exec(ctx, query, amount, id)
    if result.RowsAffected() == 0 {
        return ErrInsufficientStock
    }
    return nil
}
```

---

## 📝 Request/Response Examples

### Create Product

```bash
POST /api/v1/products
Content-Type: application/json

{
    "name": "iPhone 15 Pro",
    "sku": "IPHONE-15-PRO-256",
    "description": "Latest iPhone with titanium design",
    "price": "999.99",
    "compare_at_price": "1099.99",
    "stock_quantity": 100,
    "track_inventory": true,
    "category_id": "uuid-here",
    "is_featured": true
}
```

### Filter Products

```bash
# Get active products in Electronics category, price $100-$500
GET /api/v1/products?category_id=electronics-uuid&status=active&min_price=100&max_price=500&in_stock=true
```

### Search Products

```bash
GET /api/v1/products/search?q=wireless+headphones

# Response
{
    "success": true,
    "data": {
        "data": [
            {
                "id": "...",
                "name": "Sony WH-1000XM5 Wireless Headphones",
                "slug": "sony-wh-1000xm5-wireless-headphones",
                "price": "349.99",
                ...
            }
        ],
        "pagination": {
            "page": 1,
            "page_size": 20,
            "total": 15
        }
    }
}
```

---

## 🎯 Advanced Features

### Product Status Workflow

```
draft → active → archived
         ↓
    (can return to draft)
```

### Low Stock Alerts

```go
// Run periodically or on stock update
func (s *ProductService) GetLowStockProducts(ctx context.Context) ([]*models.Product, error) {
    // Returns products where stock_quantity <= low_stock_threshold
    return s.productRepo.GetLowStockProducts(ctx)
}
```

### Image Management

```go
// Add image with position
POST /api/v1/products/{id}/images
{
    "url": "https://cdn.example.com/product.jpg",
    "alt_text": "iPhone 15 Pro front view",
    "sort_order": 1,
    "is_primary": true
}
```

---

## 📝 Exercises

1. **Add product variants** (size, color) with separate stock tracking

2. **Implement bulk operations** (bulk update prices, bulk delete)

3. **Add product reviews** and ratings

4. **Create related products** feature

---

## 🔜 Next Chapter

In **Chapter 7: Shopping Cart**, we'll:
- Build cart management for users and guests
- Handle session-based carts
- Implement cart persistence
- Calculate totals with tax

---

## 📚 Additional Resources

- [E-commerce Database Design](https://www.databasestar.com/ecommerce-database-design/)
- [Inventory Management Best Practices](https://www.netsuite.com/portal/resource/articles/inventory-management/inventory-management-best-practices.shtml)
- [shopspring/decimal Documentation](https://github.com/shopspring/decimal)

