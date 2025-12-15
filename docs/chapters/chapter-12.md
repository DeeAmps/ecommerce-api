# Chapter 12: Search with Elasticsearch

> **Branch:** `chapter-12-elasticsearch-search`

## 🎯 Learning Objectives

By the end of this chapter, you will:
- Set up Elasticsearch for product search
- Implement full-text search with fuzzy matching
- Create faceted search with filters
- Add autocomplete suggestions
- Sync data between PostgreSQL and Elasticsearch

---

## 📚 Prerequisites

- Completed Chapters 1-11
- Elasticsearch running locally (via Docker)
- Products in database

---

## 🔍 Search Overview

### Why Elasticsearch?

| PostgreSQL LIKE | Elasticsearch |
|-----------------|---------------|
| Slow for full-text | Optimized for text search |
| No relevance scoring | Built-in scoring |
| No fuzzy matching | Handles typos |
| Basic filtering | Advanced facets |

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Data Flow                                 │
│                                                              │
│  ┌──────────┐    Write     ┌──────────────┐                │
│  │ Product  │ ────────────► │  PostgreSQL  │                │
│  │ Service  │              └──────┬───────┘                │
│  └────┬─────┘                     │                         │
│       │                           │ Sync                    │
│       │                           ▼                         │
│       │              ┌──────────────────────┐              │
│       │              │    Elasticsearch     │              │
│       │              └──────────┬───────────┘              │
│       │                         │                          │
│       │ Search                  │ Search Results           │
│       ▼                         │                          │
│  ┌──────────┐                   │                          │
│  │ Search   │◄──────────────────┘                          │
│  │ Handler  │                                               │
│  └──────────┘                                               │
└─────────────────────────────────────────────────────────────┘
```

---

## 📖 API Endpoints

### Search Products
```bash
GET /api/v1/search/products?q=iphone&category=xxx&min_price=100&max_price=1000&brand=Apple,Samsung&in_stock=true&sort=price&order=asc&page=1&page_size=20

# Response
{
    "success": true,
    "data": {
        "products": [...],
        "total": 150,
        "page": 1,
        "page_size": 20,
        "total_pages": 8,
        "facets": {
            "categories": [
                {"key": "Electronics", "count": 100},
                {"key": "Phones", "count": 50}
            ],
            "brands": [
                {"key": "Apple", "count": 80},
                {"key": "Samsung", "count": 70}
            ],
            "price_range": {
                "min": 99.99,
                "max": 1999.99,
                "avg": 599.99
            },
            "tags": [
                {"key": "smartphone", "count": 120}
            ]
        }
    }
}
```

### Autocomplete
```bash
GET /api/v1/search/autocomplete?q=iph

# Response
{
    "success": true,
    "data": ["iPhone 15 Pro", "iPhone 15", "iPhone 14 Pro Max"]
}
```

### Popular Searches
```bash
GET /api/v1/search/popular?limit=5

# Response
{
    "success": true,
    "data": ["iphone", "laptop", "headphones", "camera", "watch"]
}
```

---

## 🔧 Implementation Details

### Index Mapping

```json
{
    "mappings": {
        "properties": {
            "name": {
                "type": "text",
                "fields": {
                    "autocomplete": {
                        "type": "text",
                        "analyzer": "autocomplete"
                    },
                    "keyword": {"type": "keyword"}
                }
            },
            "description": {"type": "text"},
            "price": {"type": "float"},
            "category_name": {"type": "keyword"},
            "brand": {"type": "keyword"},
            "tags": {"type": "keyword"},
            "in_stock": {"type": "boolean"},
            "rating": {"type": "float"}
        }
    }
}
```

### Search Query Building

```go
func (c *ElasticsearchClient) buildSearchQuery(req *SearchRequest) map[string]interface{} {
    must := []map[string]interface{}{}
    filter := []map[string]interface{}{}

    // Full-text search with fuzzy matching
    if req.Query != "" {
        must = append(must, map[string]interface{}{
            "multi_match": map[string]interface{}{
                "query":     req.Query,
                "fields":    []string{"name^3", "description", "tags"},
                "fuzziness": "AUTO",
            },
        })
    }

    // Category filter
    if req.CategoryID != nil {
        filter = append(filter, map[string]interface{}{
            "term": map[string]interface{}{"category_id": *req.CategoryID},
        })
    }

    // Price range filter
    if req.MinPrice != nil || req.MaxPrice != nil {
        priceRange := map[string]interface{}{}
        if req.MinPrice != nil {
            priceRange["gte"] = *req.MinPrice
        }
        if req.MaxPrice != nil {
            priceRange["lte"] = *req.MaxPrice
        }
        filter = append(filter, map[string]interface{}{
            "range": map[string]interface{}{"price": priceRange},
        })
    }

    return map[string]interface{}{
        "query": map[string]interface{}{
            "bool": map[string]interface{}{
                "must":   must,
                "filter": filter,
            },
        },
        "aggs": map[string]interface{}{
            "categories": {"terms": {"field": "category_name"}},
            "brands":     {"terms": {"field": "brand"}},
            "price_stats": {"stats": {"field": "price"}},
        },
    }
}
```

### Autocomplete with Edge N-grams

```json
{
    "settings": {
        "analysis": {
            "analyzer": {
                "autocomplete": {
                    "tokenizer": "autocomplete_tokenizer",
                    "filter": ["lowercase"]
                }
            },
            "tokenizer": {
                "autocomplete_tokenizer": {
                    "type": "edge_ngram",
                    "min_gram": 2,
                    "max_gram": 20
                }
            }
        }
    }
}
```

### Data Sync Strategy

```go
// Sync on product changes
func (s *ProductService) Create(ctx context.Context, product *Product) error {
    // Save to PostgreSQL
    if err := s.repo.Create(ctx, product); err != nil {
        return err
    }
    
    // Index in Elasticsearch (async)
    go s.searchService.IndexProduct(ctx, product.ID)
    
    return nil
}

// Full reindex (for recovery)
func (s *SearchService) ReindexAll(ctx context.Context) error {
    pagination := &Pagination{Page: 1, PageSize: 100}
    
    for {
        products, _ := s.productRepo.ListActive(ctx, pagination)
        if len(products) == 0 {
            break
        }
        
        docs := convertToDocuments(products)
        s.es.BulkIndexProducts(ctx, docs)
        
        pagination.Page++
    }
    
    return nil
}
```

---

## 🎯 Best Practices

### 1. Async Indexing
```go
// Don't block the main request
go func() {
    s.searchService.IndexProduct(ctx, product.ID)
}()
```

### 2. Bulk Operations for Reindex
```go
// Use bulk API for efficiency
s.es.BulkIndexProducts(ctx, docs)
```

### 3. Relevance Boosting
```go
"multi_match": {
    "query":  req.Query,
    "fields": ["name^3", "description", "tags"],  // Name 3x more important
}
```

### 4. Handle Search Failures Gracefully
```go
result, err := s.searchService.SearchProducts(ctx, req)
if err != nil {
    // Fall back to database search
    return s.fallbackSearch(ctx, req)
}
```

---

## 📝 Exercises

1. **Add search suggestions** - "Did you mean?"

2. **Implement search analytics** - Track popular searches

3. **Add synonym support** - "phone" = "mobile"

4. **Create category-specific boosts** - Boost featured products

---

## 🔜 Next Chapter

In **Chapter 13: Background Jobs**, we'll:
- Set up job queue with Redis
- Create worker processes
- Handle async tasks (emails, notifications)
- Implement job retries and dead letter queues

---

## 📚 Additional Resources

- [Elasticsearch Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/index.html)
- [go-elasticsearch Library](https://github.com/elastic/go-elasticsearch)
- [Elasticsearch Query DSL](https://www.elastic.co/guide/en/elasticsearch/reference/current/query-dsl.html)

