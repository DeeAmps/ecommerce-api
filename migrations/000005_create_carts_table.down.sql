-- ============================================
-- Rollback: Drop Cart Tables
-- ============================================

DROP FUNCTION IF EXISTS merge_guest_cart_to_user(VARCHAR(255), UUID);
DROP TRIGGER IF EXISTS set_cart_items_updated_at ON cart_items;
DROP TRIGGER IF EXISTS set_carts_updated_at ON carts;
DROP TABLE IF EXISTS cart_items;
DROP TABLE IF EXISTS carts;

