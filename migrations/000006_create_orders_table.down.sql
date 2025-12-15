-- ============================================
-- Rollback: Drop Orders Tables
-- ============================================

DROP TRIGGER IF EXISTS record_order_status_change_trigger ON orders;
DROP FUNCTION IF EXISTS record_order_status_change();
DROP TRIGGER IF EXISTS set_order_number_trigger ON orders;
DROP FUNCTION IF EXISTS set_order_number();
DROP TRIGGER IF EXISTS set_orders_updated_at ON orders;
DROP TABLE IF EXISTS order_status_history;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP SEQUENCE IF EXISTS order_number_seq;
DROP FUNCTION IF EXISTS generate_order_number();
DROP TYPE IF EXISTS payment_method;
DROP TYPE IF EXISTS payment_status;
DROP TYPE IF EXISTS order_status;

