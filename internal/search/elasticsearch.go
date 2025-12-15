// Package search - Elasticsearch Client
//
// Chapter 12: Search with Elasticsearch
// =====================================
// Full-text search for products

package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/google/uuid"

	"github.com/yourusername/go-ecommerce/internal/config"
)

// ElasticsearchClient wraps the ES client
type ElasticsearchClient struct {
	client      *elasticsearch.Client
	indexPrefix string
}

// NewElasticsearchClient creates a new ES client
func NewElasticsearchClient(cfg *config.ElasticConfig) (*ElasticsearchClient, error) {
	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{cfg.URL},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create ES client: %w", err)
	}

	// Test connection
	res, err := es.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ES: %w", err)
	}
	defer res.Body.Close()

	return &ElasticsearchClient{
		client:      es,
		indexPrefix: cfg.IndexPrefix,
	}, nil
}

// indexName returns the full index name
func (c *ElasticsearchClient) indexName(name string) string {
	return c.indexPrefix + "_" + name
}

// ============================================================
// INDEX MANAGEMENT
// ============================================================

// ProductMapping defines the Elasticsearch mapping for products
const ProductMapping = `
{
    "settings": {
        "number_of_shards": 1,
        "number_of_replicas": 0,
        "analysis": {
            "analyzer": {
                "autocomplete": {
                    "type": "custom",
                    "tokenizer": "autocomplete_tokenizer",
                    "filter": ["lowercase"]
                },
                "autocomplete_search": {
                    "type": "custom",
                    "tokenizer": "standard",
                    "filter": ["lowercase"]
                }
            },
            "tokenizer": {
                "autocomplete_tokenizer": {
                    "type": "edge_ngram",
                    "min_gram": 2,
                    "max_gram": 20,
                    "token_chars": ["letter", "digit"]
                }
            }
        }
    },
    "mappings": {
        "properties": {
            "id": {"type": "keyword"},
            "name": {
                "type": "text",
                "analyzer": "standard",
                "fields": {
                    "autocomplete": {
                        "type": "text",
                        "analyzer": "autocomplete",
                        "search_analyzer": "autocomplete_search"
                    },
                    "keyword": {"type": "keyword"}
                }
            },
            "slug": {"type": "keyword"},
            "description": {"type": "text"},
            "short_description": {"type": "text"},
            "sku": {"type": "keyword"},
            "price": {"type": "float"},
            "compare_at_price": {"type": "float"},
            "category_id": {"type": "keyword"},
            "category_name": {"type": "keyword"},
            "category_path": {"type": "keyword"},
            "brand": {"type": "keyword"},
            "tags": {"type": "keyword"},
            "attributes": {"type": "object"},
            "stock_quantity": {"type": "integer"},
            "in_stock": {"type": "boolean"},
            "status": {"type": "keyword"},
            "rating": {"type": "float"},
            "review_count": {"type": "integer"},
            "image_url": {"type": "keyword"},
            "created_at": {"type": "date"},
            "updated_at": {"type": "date"}
        }
    }
}
`

// CreateProductIndex creates the products index
func (c *ElasticsearchClient) CreateProductIndex(ctx context.Context) error {
	indexName := c.indexName("products")

	// Check if index exists
	res, err := c.client.Indices.Exists([]string{indexName})
	if err != nil {
		return fmt.Errorf("failed to check index: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 200 {
		// Index exists
		return nil
	}

	// Create index
	res, err = c.client.Indices.Create(
		indexName,
		c.client.Indices.Create.WithBody(strings.NewReader(ProductMapping)),
	)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to create index: %s", res.String())
	}

	return nil
}

// DeleteProductIndex deletes the products index
func (c *ElasticsearchClient) DeleteProductIndex(ctx context.Context) error {
	indexName := c.indexName("products")

	res, err := c.client.Indices.Delete([]string{indexName})
	if err != nil {
		return fmt.Errorf("failed to delete index: %w", err)
	}
	defer res.Body.Close()

	return nil
}

// ============================================================
// DOCUMENT OPERATIONS
// ============================================================

// ProductDocument represents a product in Elasticsearch
type ProductDocument struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	Slug             string                 `json:"slug"`
	Description      string                 `json:"description"`
	ShortDescription string                 `json:"short_description"`
	SKU              string                 `json:"sku"`
	Price            float64                `json:"price"`
	CompareAtPrice   *float64               `json:"compare_at_price,omitempty"`
	CategoryID       string                 `json:"category_id"`
	CategoryName     string                 `json:"category_name"`
	CategoryPath     []string               `json:"category_path"`
	Brand            string                 `json:"brand,omitempty"`
	Tags             []string               `json:"tags,omitempty"`
	Attributes       map[string]interface{} `json:"attributes,omitempty"`
	StockQuantity    int                    `json:"stock_quantity"`
	InStock          bool                   `json:"in_stock"`
	Status           string                 `json:"status"`
	Rating           float64                `json:"rating"`
	ReviewCount      int                    `json:"review_count"`
	ImageURL         string                 `json:"image_url,omitempty"`
	CreatedAt        string                 `json:"created_at"`
	UpdatedAt        string                 `json:"updated_at"`
}

// IndexProduct indexes a single product
func (c *ElasticsearchClient) IndexProduct(ctx context.Context, doc *ProductDocument) error {
	indexName := c.indexName("products")

	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      indexName,
		DocumentID: doc.ID,
		Body:       bytes.NewReader(body),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, c.client)
	if err != nil {
		return fmt.Errorf("failed to index document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to index document: %s", res.String())
	}

	return nil
}

// BulkIndexProducts indexes multiple products
func (c *ElasticsearchClient) BulkIndexProducts(ctx context.Context, docs []*ProductDocument) error {
	indexName := c.indexName("products")

	var buf bytes.Buffer
	for _, doc := range docs {
		// Action line
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": indexName,
				"_id":    doc.ID,
			},
		}
		metaLine, _ := json.Marshal(meta)
		buf.Write(metaLine)
		buf.WriteByte('\n')

		// Document line
		docLine, _ := json.Marshal(doc)
		buf.Write(docLine)
		buf.WriteByte('\n')
	}

	res, err := c.client.Bulk(bytes.NewReader(buf.Bytes()), c.client.Bulk.WithRefresh("true"))
	if err != nil {
		return fmt.Errorf("failed to bulk index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk index error: %s", res.String())
	}

	return nil
}

// DeleteProduct removes a product from the index
func (c *ElasticsearchClient) DeleteProduct(ctx context.Context, productID uuid.UUID) error {
	indexName := c.indexName("products")

	res, err := c.client.Delete(indexName, productID.String())
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	defer res.Body.Close()

	return nil
}

// ============================================================
// SEARCH OPERATIONS
// ============================================================

// SearchRequest represents a product search request
type SearchRequest struct {
	Query        string            `json:"query"`
	CategoryID   *string           `json:"category_id,omitempty"`
	MinPrice     *float64          `json:"min_price,omitempty"`
	MaxPrice     *float64          `json:"max_price,omitempty"`
	InStock      *bool             `json:"in_stock,omitempty"`
	Brand        []string          `json:"brand,omitempty"`
	Tags         []string          `json:"tags,omitempty"`
	Attributes   map[string]string `json:"attributes,omitempty"`
	SortBy       string            `json:"sort_by,omitempty"`
	SortOrder    string            `json:"sort_order,omitempty"`
	Page         int               `json:"page"`
	PageSize     int               `json:"page_size"`
}

// SearchResponse represents a product search response
type SearchResponse struct {
	Products   []*ProductDocument `json:"products"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
	Facets     *SearchFacets      `json:"facets,omitempty"`
}

// SearchFacets represents aggregated facets
type SearchFacets struct {
	Categories []FacetBucket `json:"categories,omitempty"`
	Brands     []FacetBucket `json:"brands,omitempty"`
	PriceRange *PriceRange   `json:"price_range,omitempty"`
	Tags       []FacetBucket `json:"tags,omitempty"`
}

// FacetBucket represents a facet bucket
type FacetBucket struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

// PriceRange represents price range aggregation
type PriceRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
	Avg float64 `json:"avg"`
}

// SearchProducts performs a full-text product search
func (c *ElasticsearchClient) SearchProducts(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	indexName := c.indexName("products")

	// Build query
	query := c.buildSearchQuery(req)

	body, _ := json.Marshal(query)

	res, err := c.client.Search(
		c.client.Search.WithContext(ctx),
		c.client.Search.WithIndex(indexName),
		c.client.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.String())
	}

	return c.parseSearchResponse(res.Body, req)
}

// buildSearchQuery builds an Elasticsearch query
func (c *ElasticsearchClient) buildSearchQuery(req *SearchRequest) map[string]interface{} {
	// Build bool query
	must := []map[string]interface{}{}
	filter := []map[string]interface{}{}

	// Text search
	if req.Query != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  req.Query,
				"fields": []string{"name^3", "description", "short_description", "sku", "tags"},
				"type":   "best_fields",
				"fuzziness": "AUTO",
			},
		})
	}

	// Only active products
	filter = append(filter, map[string]interface{}{
		"term": map[string]interface{}{"status": "active"},
	})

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

	// In stock filter
	if req.InStock != nil && *req.InStock {
		filter = append(filter, map[string]interface{}{
			"term": map[string]interface{}{"in_stock": true},
		})
	}

	// Brand filter
	if len(req.Brand) > 0 {
		filter = append(filter, map[string]interface{}{
			"terms": map[string]interface{}{"brand": req.Brand},
		})
	}

	// Tags filter
	if len(req.Tags) > 0 {
		filter = append(filter, map[string]interface{}{
			"terms": map[string]interface{}{"tags": req.Tags},
		})
	}

	// Build bool query
	boolQuery := map[string]interface{}{}
	if len(must) > 0 {
		boolQuery["must"] = must
	} else {
		boolQuery["must"] = []map[string]interface{}{
			{"match_all": map[string]interface{}{}},
		}
	}
	if len(filter) > 0 {
		boolQuery["filter"] = filter
	}

	// Sorting
	sort := []map[string]interface{}{}
	switch req.SortBy {
	case "price":
		order := "asc"
		if req.SortOrder == "desc" {
			order = "desc"
		}
		sort = append(sort, map[string]interface{}{"price": order})
	case "name":
		order := "asc"
		if req.SortOrder == "desc" {
			order = "desc"
		}
		sort = append(sort, map[string]interface{}{"name.keyword": order})
	case "rating":
		sort = append(sort, map[string]interface{}{"rating": "desc"})
	case "newest":
		sort = append(sort, map[string]interface{}{"created_at": "desc"})
	default:
		if req.Query != "" {
			sort = append(sort, map[string]interface{}{"_score": "desc"})
		} else {
			sort = append(sort, map[string]interface{}{"created_at": "desc"})
		}
	}

	// Pagination
	from := (req.Page - 1) * req.PageSize
	if from < 0 {
		from = 0
	}

	// Aggregations for facets
	aggs := map[string]interface{}{
		"categories": map[string]interface{}{
			"terms": map[string]interface{}{"field": "category_name", "size": 20},
		},
		"brands": map[string]interface{}{
			"terms": map[string]interface{}{"field": "brand", "size": 20},
		},
		"price_stats": map[string]interface{}{
			"stats": map[string]interface{}{"field": "price"},
		},
		"tags": map[string]interface{}{
			"terms": map[string]interface{}{"field": "tags", "size": 30},
		},
	}

	return map[string]interface{}{
		"query": map[string]interface{}{"bool": boolQuery},
		"sort":  sort,
		"from":  from,
		"size":  req.PageSize,
		"aggs":  aggs,
	}
}

// parseSearchResponse parses the ES response
func (c *ElasticsearchClient) parseSearchResponse(body io.Reader, req *SearchRequest) (*SearchResponse, error) {
	var result struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source ProductDocument `json:"_source"`
				Score  float64         `json:"_score"`
			} `json:"hits"`
		} `json:"hits"`
		Aggregations struct {
			Categories struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
				} `json:"buckets"`
			} `json:"categories"`
			Brands struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
				} `json:"buckets"`
			} `json:"brands"`
			PriceStats struct {
				Min float64 `json:"min"`
				Max float64 `json:"max"`
				Avg float64 `json:"avg"`
			} `json:"price_stats"`
			Tags struct {
				Buckets []struct {
					Key      string `json:"key"`
					DocCount int64  `json:"doc_count"`
				} `json:"buckets"`
			} `json:"tags"`
		} `json:"aggregations"`
	}

	if err := json.NewDecoder(body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Build response
	products := make([]*ProductDocument, len(result.Hits.Hits))
	for i, hit := range result.Hits.Hits {
		doc := hit.Source
		products[i] = &doc
	}

	// Build facets
	facets := &SearchFacets{
		PriceRange: &PriceRange{
			Min: result.Aggregations.PriceStats.Min,
			Max: result.Aggregations.PriceStats.Max,
			Avg: result.Aggregations.PriceStats.Avg,
		},
	}

	for _, bucket := range result.Aggregations.Categories.Buckets {
		facets.Categories = append(facets.Categories, FacetBucket{
			Key:   bucket.Key,
			Count: bucket.DocCount,
		})
	}

	for _, bucket := range result.Aggregations.Brands.Buckets {
		facets.Brands = append(facets.Brands, FacetBucket{
			Key:   bucket.Key,
			Count: bucket.DocCount,
		})
	}

	for _, bucket := range result.Aggregations.Tags.Buckets {
		facets.Tags = append(facets.Tags, FacetBucket{
			Key:   bucket.Key,
			Count: bucket.DocCount,
		})
	}

	total := result.Hits.Total.Value
	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &SearchResponse{
		Products:   products,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
		Facets:     facets,
	}, nil
}

// ============================================================
// AUTOCOMPLETE
// ============================================================

// Autocomplete returns autocomplete suggestions
func (c *ElasticsearchClient) Autocomplete(ctx context.Context, query string, limit int) ([]string, error) {
	indexName := c.indexName("products")

	searchQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []map[string]interface{}{
					{
						"match": map[string]interface{}{
							"name.autocomplete": query,
						},
					},
				},
				"filter": []map[string]interface{}{
					{"term": map[string]interface{}{"status": "active"}},
				},
			},
		},
		"_source": []string{"name"},
		"size":    limit,
	}

	body, _ := json.Marshal(searchQuery)

	res, err := c.client.Search(
		c.client.Search.WithContext(ctx),
		c.client.Search.WithIndex(indexName),
		c.client.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, fmt.Errorf("autocomplete failed: %w", err)
	}
	defer res.Body.Close()

	var result struct {
		Hits struct {
			Hits []struct {
				Source struct {
					Name string `json:"name"`
				} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	suggestions := make([]string, len(result.Hits.Hits))
	for i, hit := range result.Hits.Hits {
		suggestions[i] = hit.Source.Name
	}

	return suggestions, nil
}

