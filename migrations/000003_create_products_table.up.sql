-- ============================================
-- Migration: Create Products Table
-- Chapter 2: Database Design & PostgreSQL
-- ============================================
-- Products are the core of our e-commerce platform

-- Enable trigram extension for fuzzy text search
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Product status enum
CREATE TYPE product_status AS ENUM ('draft', 'active', 'archived');

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Basic info
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    description TEXT,
    short_description VARCHAR(500),
    
    -- SKU (Stock Keeping Unit) - unique product identifier
    sku VARCHAR(100) NOT NULL,
    
    -- Pricing (using NUMERIC for exact decimal precision)
    -- NEVER use FLOAT for money!
    price NUMERIC(10, 2) NOT NULL CHECK (price >= 0),
    compare_at_price NUMERIC(10, 2) CHECK (compare_at_price >= 0),
    cost_price NUMERIC(10, 2) CHECK (cost_price >= 0),
    
    -- Inventory
    stock_quantity INTEGER NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
    low_stock_threshold INTEGER DEFAULT 10,
    track_inventory BOOLEAN NOT NULL DEFAULT TRUE,
    allow_backorder BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Categorization
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    
    -- Physical properties
    weight NUMERIC(10, 3), -- in kg
    length NUMERIC(10, 2), -- in cm
    width NUMERIC(10, 2),
    height NUMERIC(10, 2),
    
    -- SEO
    meta_title VARCHAR(255),
    meta_description TEXT,
    
    -- Status
    status product_status NOT NULL DEFAULT 'draft',
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Timestamps
    published_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT products_slug_unique UNIQUE (slug),
    CONSTRAINT products_sku_unique UNIQUE (sku)
);

-- ============================================
-- Product Images Table
-- ============================================
-- One product can have multiple images
CREATE TABLE product_images (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    url VARCHAR(500) NOT NULL,
    alt_text VARCHAR(255),
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- ============================================
-- Product Tags Table
-- ============================================
-- Flexible tagging system for products
CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(50) NOT NULL,
    slug VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT tags_slug_unique UNIQUE (slug)
);

-- Junction table for many-to-many relationship
CREATE TABLE product_tags (
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (product_id, tag_id)
);

-- ============================================
-- Indexes
-- ============================================

-- Slug lookup
CREATE INDEX idx_products_slug ON products(slug);

-- SKU lookup
CREATE INDEX idx_products_sku ON products(sku);

-- Category filter
CREATE INDEX idx_products_category_id ON products(category_id);

-- Status filter
CREATE INDEX idx_products_status ON products(status);

-- Featured products
CREATE INDEX idx_products_is_featured ON products(is_featured) WHERE is_featured = TRUE;

-- Price range queries
CREATE INDEX idx_products_price ON products(price);

-- Stock queries
CREATE INDEX idx_products_stock ON products(stock_quantity);

-- Full-text search index (Chapter 14 will add Elasticsearch)
CREATE INDEX idx_products_name_trgm ON products USING gin(name gin_trgm_ops);
CREATE INDEX idx_products_description_trgm ON products USING gin(description gin_trgm_ops);

-- Product images
CREATE INDEX idx_product_images_product_id ON product_images(product_id);
CREATE INDEX idx_product_images_is_primary ON product_images(product_id, is_primary) WHERE is_primary = TRUE;

-- Tags
CREATE INDEX idx_tags_slug ON tags(slug);
CREATE INDEX idx_product_tags_product_id ON product_tags(product_id);
CREATE INDEX idx_product_tags_tag_id ON product_tags(tag_id);

-- ============================================
-- Triggers
-- ============================================
CREATE TRIGGER set_products_updated_at
    BEFORE UPDATE ON products
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

-- ============================================
-- Comments
-- ============================================
COMMENT ON TABLE products IS 'Product catalog for the e-commerce store';
COMMENT ON COLUMN products.price IS 'Current selling price in store currency';
COMMENT ON COLUMN products.compare_at_price IS 'Original price for showing discounts';
COMMENT ON COLUMN products.cost_price IS 'Cost to purchase/manufacture (for profit calculations)';
COMMENT ON COLUMN products.sku IS 'Stock Keeping Unit - unique product identifier';

