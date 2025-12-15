-- ============================================
-- Migration: Create Addresses Table
-- Chapter 2: Database Design & PostgreSQL
-- ============================================
-- Users can have multiple addresses (billing, shipping)

-- Address type enum
CREATE TYPE address_type AS ENUM ('shipping', 'billing');

CREATE TABLE addresses (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Owner
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    -- Address type
    type address_type NOT NULL DEFAULT 'shipping',
    
    -- Is this the default address for its type?
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Address details
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    company VARCHAR(100),
    address_line1 VARCHAR(255) NOT NULL,
    address_line2 VARCHAR(255),
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100),
    postal_code VARCHAR(20) NOT NULL,
    country VARCHAR(2) NOT NULL, -- ISO 3166-1 alpha-2 code
    phone VARCHAR(20),
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- ============================================
-- Indexes
-- ============================================

-- User's addresses
CREATE INDEX idx_addresses_user_id ON addresses(user_id);

-- Default address lookup
CREATE INDEX idx_addresses_user_default ON addresses(user_id, type, is_default) 
    WHERE is_default = TRUE;

-- ============================================
-- Trigger
-- ============================================
CREATE TRIGGER set_addresses_updated_at
    BEFORE UPDATE ON addresses
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

-- ============================================
-- Function to ensure only one default per type
-- ============================================
CREATE OR REPLACE FUNCTION ensure_single_default_address()
RETURNS TRIGGER AS $$
BEGIN
    -- If setting as default, unset other defaults of same type
    IF NEW.is_default = TRUE THEN
        UPDATE addresses
        SET is_default = FALSE
        WHERE user_id = NEW.user_id
          AND type = NEW.type
          AND id != NEW.id
          AND is_default = TRUE;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER ensure_single_default_address_trigger
    AFTER INSERT OR UPDATE OF is_default ON addresses
    FOR EACH ROW
    WHEN (NEW.is_default = TRUE)
    EXECUTE FUNCTION ensure_single_default_address();

-- ============================================
-- Comments
-- ============================================
COMMENT ON TABLE addresses IS 'User shipping and billing addresses';
COMMENT ON COLUMN addresses.country IS 'ISO 3166-1 alpha-2 country code (e.g., US, GB, DE)';

