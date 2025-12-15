-- ============================================
-- Rollback: Drop Products Tables
-- ============================================

DROP TRIGGER IF EXISTS set_products_updated_at ON products;
DROP TABLE IF EXISTS product_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS product_images;
DROP TABLE IF EXISTS products;
DROP TYPE IF EXISTS product_status;

