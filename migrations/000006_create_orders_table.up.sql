-- ============================================
-- Migration: Create Orders Tables
-- Chapter 2: Database Design & PostgreSQL
-- ============================================
-- Orders track purchases from checkout to fulfillment

-- Order status enum (state machine)
CREATE TYPE order_status AS ENUM (
    'pending',      -- Order created, awaiting payment
    'paid',         -- Payment received
    'processing',   -- Order being prepared
    'shipped',      -- Order shipped to customer
    'delivered',    -- Order delivered
    'cancelled',    -- Order cancelled
    'refunded'      -- Order refunded
);

-- Payment status enum
CREATE TYPE payment_status AS ENUM (
    'pending',
    'processing',
    'succeeded',
    'failed',
    'refunded',
    'partially_refunded'
);

-- Payment method enum
CREATE TYPE payment_method AS ENUM (
    'credit_card',
    'debit_card',
    'paypal',
    'stripe',
    'bank_transfer',
    'cash_on_delivery'
);

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Order number (human-readable)
    order_number VARCHAR(50) NOT NULL,
    
    -- Customer
    user_id UUID NOT NULL REFERENCES users(id),
    
    -- Status
    status order_status NOT NULL DEFAULT 'pending',
    
    -- Pricing (all amounts stored in cents/smallest currency unit)
    subtotal NUMERIC(12, 2) NOT NULL,
    discount_amount NUMERIC(12, 2) NOT NULL DEFAULT 0,
    tax_amount NUMERIC(12, 2) NOT NULL DEFAULT 0,
    shipping_amount NUMERIC(12, 2) NOT NULL DEFAULT 0,
    total NUMERIC(12, 2) NOT NULL,
    
    -- Currency (ISO 4217 code)
    currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    
    -- Payment
    payment_status payment_status NOT NULL DEFAULT 'pending',
    payment_method payment_method,
    payment_intent_id VARCHAR(255), -- Stripe payment intent
    
    -- Shipping address (denormalized for historical accuracy)
    shipping_first_name VARCHAR(100) NOT NULL,
    shipping_last_name VARCHAR(100) NOT NULL,
    shipping_company VARCHAR(100),
    shipping_address_line1 VARCHAR(255) NOT NULL,
    shipping_address_line2 VARCHAR(255),
    shipping_city VARCHAR(100) NOT NULL,
    shipping_state VARCHAR(100),
    shipping_postal_code VARCHAR(20) NOT NULL,
    shipping_country VARCHAR(2) NOT NULL,
    shipping_phone VARCHAR(20),
    
    -- Billing address (denormalized)
    billing_first_name VARCHAR(100) NOT NULL,
    billing_last_name VARCHAR(100) NOT NULL,
    billing_company VARCHAR(100),
    billing_address_line1 VARCHAR(255) NOT NULL,
    billing_address_line2 VARCHAR(255),
    billing_city VARCHAR(100) NOT NULL,
    billing_state VARCHAR(100),
    billing_postal_code VARCHAR(20) NOT NULL,
    billing_country VARCHAR(2) NOT NULL,
    billing_phone VARCHAR(20),
    
    -- Notes
    customer_notes TEXT,
    internal_notes TEXT,
    
    -- Tracking
    tracking_number VARCHAR(100),
    tracking_url VARCHAR(500),
    
    -- Timestamps
    paid_at TIMESTAMP WITH TIME ZONE,
    shipped_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    cancelled_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT orders_order_number_unique UNIQUE (order_number)
);

-- Order items (snapshot of products at purchase time)
CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    -- Order reference
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    
    -- Product reference (may be deleted, so we keep a snapshot)
    product_id UUID REFERENCES products(id) ON DELETE SET NULL,
    
    -- Snapshot of product at purchase time
    product_name VARCHAR(255) NOT NULL,
    product_sku VARCHAR(100) NOT NULL,
    product_image_url VARCHAR(500),
    
    -- Pricing
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(10, 2) NOT NULL,
    total_price NUMERIC(12, 2) NOT NULL,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Order status history for tracking
CREATE TABLE order_status_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    status order_status NOT NULL,
    notes TEXT,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- ============================================
-- Function to generate order number
-- ============================================
CREATE OR REPLACE FUNCTION generate_order_number()
RETURNS VARCHAR(50) AS $$
DECLARE
    v_date_part VARCHAR(8);
    v_sequence_part VARCHAR(6);
    v_random_part VARCHAR(4);
BEGIN
    -- Format: ORD-YYYYMMDD-XXXXXX-RRRR
    v_date_part := TO_CHAR(NOW(), 'YYYYMMDD');
    v_sequence_part := LPAD(NEXTVAL('order_number_seq')::TEXT, 6, '0');
    v_random_part := LPAD(FLOOR(RANDOM() * 10000)::TEXT, 4, '0');
    
    RETURN 'ORD-' || v_date_part || '-' || v_sequence_part || '-' || v_random_part;
END;
$$ LANGUAGE plpgsql;

-- Sequence for order numbers
CREATE SEQUENCE order_number_seq START WITH 1;

-- ============================================
-- Indexes
-- ============================================

-- Order number lookup
CREATE INDEX idx_orders_order_number ON orders(order_number);

-- User's orders
CREATE INDEX idx_orders_user_id ON orders(user_id);

-- Status filter
CREATE INDEX idx_orders_status ON orders(status);

-- Payment status
CREATE INDEX idx_orders_payment_status ON orders(payment_status);

-- Date range queries
CREATE INDEX idx_orders_created_at ON orders(created_at DESC);

-- Payment intent lookup (for webhooks)
CREATE INDEX idx_orders_payment_intent_id ON orders(payment_intent_id) 
    WHERE payment_intent_id IS NOT NULL;

-- Order items
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);

-- Order history
CREATE INDEX idx_order_status_history_order_id ON order_status_history(order_id);

-- ============================================
-- Triggers
-- ============================================
CREATE TRIGGER set_orders_updated_at
    BEFORE UPDATE ON orders
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_updated_at();

-- Auto-generate order number on insert
CREATE OR REPLACE FUNCTION set_order_number()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.order_number IS NULL OR NEW.order_number = '' THEN
        NEW.order_number := generate_order_number();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_order_number_trigger
    BEFORE INSERT ON orders
    FOR EACH ROW
    EXECUTE FUNCTION set_order_number();

-- Record status changes automatically
CREATE OR REPLACE FUNCTION record_order_status_change()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.status IS DISTINCT FROM NEW.status THEN
        INSERT INTO order_status_history (order_id, status, notes)
        VALUES (NEW.id, NEW.status, 'Status changed from ' || OLD.status || ' to ' || NEW.status);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER record_order_status_change_trigger
    AFTER UPDATE OF status ON orders
    FOR EACH ROW
    EXECUTE FUNCTION record_order_status_change();

-- ============================================
-- Comments
-- ============================================
COMMENT ON TABLE orders IS 'Customer orders';
COMMENT ON TABLE order_items IS 'Line items in orders (snapshot of product at purchase time)';
COMMENT ON TABLE order_status_history IS 'Audit log of order status changes';
COMMENT ON COLUMN orders.shipping_first_name IS 'Denormalized address for historical accuracy';

