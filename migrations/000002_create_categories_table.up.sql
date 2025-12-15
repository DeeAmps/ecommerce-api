-- ============================================
-- Migration: Create Categories Table
-- Chapter 2: Database Design & PostgreSQL
-- ============================================
-- Categories support hierarchical structure (parent-child)
-- using the adjacency list pattern.

CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Category name
    name VARCHAR(100) NOT NULL,
    
    -- URL-friendly slug (e.g., "electronics", "mens-clothing")
    slug VARCHAR(100) NOT NULL,
    
    -- Optional description
    description TEXT,
    
    -- Parent category for hierarchical structure
    -- NULL means this is a top-level category
    parent_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    
    -- Display order within parent
    sort_order INTEGER NOT NULL DEFAULT 0,
    
    -- SEO fields
    meta_title VARCHAR(255),
    meta_description TEXT,
    
    -- Category image
    image_url VARCHAR(500),
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Unique slug constraint
    CONSTRAINT categories_slug_unique UNIQUE (slug)
);

-- ============================================
-- Indexes
-- ============================================

-- Slug lookup for URL routing
CREATE INDEX idx_categories_slug ON categories(slug);

-- Parent lookup for building trees
CREATE INDEX idx_categories_parent_id ON categories(parent_id);

-- Active categories
CREATE INDEX idx_categories_is_active ON categories(is_active);

-- Sorting within parent
CREATE INDEX idx_categories_sort_order ON categories(parent_id, sort_order);

-- ============================================
-- Trigger for updated_at
-- ============================================
CREATE TRIGGER set_categories_updated_at
    BEFORE UPDATE ON categories
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

-- ============================================
-- Seed initial categories
-- ============================================
INSERT INTO categories (name, slug, description, sort_order) VALUES
    ('Electronics', 'electronics', 'Electronic devices and gadgets', 1),
    ('Clothing', 'clothing', 'Apparel and fashion items', 2),
    ('Home & Garden', 'home-garden', 'Home improvement and garden supplies', 3),
    ('Sports & Outdoors', 'sports-outdoors', 'Sporting goods and outdoor equipment', 4),
    ('Books', 'books', 'Books, eBooks, and audiobooks', 5);

-- Add subcategories
INSERT INTO categories (name, slug, description, parent_id, sort_order)
SELECT 'Smartphones', 'smartphones', 'Mobile phones and accessories', id, 1
FROM categories WHERE slug = 'electronics';

INSERT INTO categories (name, slug, description, parent_id, sort_order)
SELECT 'Laptops', 'laptops', 'Laptops and notebooks', id, 2
FROM categories WHERE slug = 'electronics';

INSERT INTO categories (name, slug, description, parent_id, sort_order)
SELECT 'Men''s Clothing', 'mens-clothing', 'Clothing for men', id, 1
FROM categories WHERE slug = 'clothing';

INSERT INTO categories (name, slug, description, parent_id, sort_order)
SELECT 'Women''s Clothing', 'womens-clothing', 'Clothing for women', id, 2
FROM categories WHERE slug = 'clothing';

-- ============================================
-- Comments
-- ============================================
COMMENT ON TABLE categories IS 'Product categories with hierarchical support';
COMMENT ON COLUMN categories.parent_id IS 'Reference to parent category for hierarchy';
COMMENT ON COLUMN categories.slug IS 'URL-friendly identifier for the category';

