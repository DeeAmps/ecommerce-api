-- ============================================
-- Rollback: Drop Addresses Table
-- ============================================

DROP TRIGGER IF EXISTS ensure_single_default_address_trigger ON addresses;
DROP FUNCTION IF EXISTS ensure_single_default_address();
DROP TRIGGER IF EXISTS set_addresses_updated_at ON addresses;
DROP TABLE IF EXISTS addresses;
DROP TYPE IF EXISTS address_type;

