-- ============================================
-- Migration: Create Shopping Cart Tables
-- Chapter 2: Database Design & PostgreSQL
-- ============================================
-- Shopping cart can be associated with a user or session

CREATE TABLE carts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- User association (nullable for guest carts)
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    
    -- Session ID for guest carts
    session_id VARCHAR(255),
    
    -- Cart status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Timestamps
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Either user_id or session_id must be set
    CONSTRAINT cart_owner_check CHECK (
        user_id IS NOT NULL OR session_id IS NOT NULL
    )
);

CREATE TABLE cart_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Cart reference
    cart_id UUID NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    
    -- Product reference
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    
    -- Quantity
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    
    -- Price at time of adding (for tracking price changes)
    unit_price NUMERIC(10, 2) NOT NULL,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Each product can only be in a cart once
    CONSTRAINT cart_items_unique_product UNIQUE (cart_id, product_id)
);

-- ============================================
-- Indexes
-- ============================================

-- User's cart
CREATE INDEX idx_carts_user_id ON carts(user_id);

-- Session cart
CREATE INDEX idx_carts_session_id ON carts(session_id);

-- Active carts
CREATE INDEX idx_carts_is_active ON carts(is_active) WHERE is_active = TRUE;

-- Expired carts (for cleanup jobs)
CREATE INDEX idx_carts_expires_at ON carts(expires_at) WHERE expires_at IS NOT NULL;

-- Cart items lookup
CREATE INDEX idx_cart_items_cart_id ON cart_items(cart_id);
CREATE INDEX idx_cart_items_product_id ON cart_items(product_id);

-- ============================================
-- Triggers
-- ============================================
CREATE TRIGGER set_carts_updated_at
    BEFORE UPDATE ON carts
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

CREATE TRIGGER set_cart_items_updated_at
    BEFORE UPDATE ON cart_items
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

-- ============================================
-- Function to merge guest cart with user cart
-- ============================================
CREATE OR REPLACE FUNCTION merge_guest_cart_to_user(
    p_session_id VARCHAR(255),
    p_user_id UUID
)
RETURNS UUID AS $$
DECLARE
    v_guest_cart_id UUID;
    v_user_cart_id UUID;
BEGIN
    -- Find guest cart
    SELECT id INTO v_guest_cart_id
    FROM carts
    WHERE session_id = p_session_id AND is_active = TRUE
    LIMIT 1;
    
    -- If no guest cart, nothing to merge
    IF v_guest_cart_id IS NULL THEN
        RETURN NULL;
    END IF;
    
    -- Find or create user cart
    SELECT id INTO v_user_cart_id
    FROM carts
    WHERE user_id = p_user_id AND is_active = TRUE
    LIMIT 1;
    
    IF v_user_cart_id IS NULL THEN
        -- Just assign guest cart to user
        UPDATE carts
        SET user_id = p_user_id, session_id = NULL
        WHERE id = v_guest_cart_id;
        RETURN v_guest_cart_id;
    ELSE
        -- Merge items: add quantities for existing products, insert new
        INSERT INTO cart_items (cart_id, product_id, quantity, unit_price)
        SELECT v_user_cart_id, product_id, quantity, unit_price
        FROM cart_items
        WHERE cart_id = v_guest_cart_id
        ON CONFLICT (cart_id, product_id) DO UPDATE
        SET quantity = cart_items.quantity + EXCLUDED.quantity;
        
        -- Deactivate guest cart
        UPDATE carts SET is_active = FALSE WHERE id = v_guest_cart_id;
        
        RETURN v_user_cart_id;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- ============================================
-- Comments
-- ============================================
COMMENT ON TABLE carts IS 'Shopping carts for users and guests';
COMMENT ON TABLE cart_items IS 'Items in shopping carts';
COMMENT ON FUNCTION merge_guest_cart_to_user IS 'Merges a guest cart into a user cart after login';

