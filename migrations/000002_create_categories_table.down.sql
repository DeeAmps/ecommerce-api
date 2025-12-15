-- ============================================
-- Rollback: Drop Categories Table
-- ============================================

DROP TRIGGER IF EXISTS set_categories_updated_at ON categories;
DROP TABLE IF EXISTS categories;

