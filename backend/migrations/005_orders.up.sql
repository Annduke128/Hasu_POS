-- Orders
CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_number VARCHAR(30) NOT NULL UNIQUE,    -- BRANCH-YYYYMMDD-XXXX
    branch_id UUID NOT NULL REFERENCES branches(id),
    created_by UUID NOT NULL REFERENCES accounts(id),
    
    -- Amounts
    subtotal NUMERIC(15,2) NOT NULL DEFAULT 0,       -- before discount, before VAT adjustment
    discount_amount NUMERIC(15,2) NOT NULL DEFAULT 0, -- total discount from promos
    vat_amount NUMERIC(15,2) NOT NULL DEFAULT 0,      -- total VAT
    total_amount NUMERIC(15,2) NOT NULL DEFAULT 0,    -- final total customer pays
    
    -- Payment
    payment_method VARCHAR(20) NOT NULL CHECK (payment_method IN ('cash', 'transfer', 'card')),
    payment_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    change_amount NUMERIC(15,2) NOT NULL DEFAULT 0,   -- for cash: paid - total
    
    -- Status
    status VARCHAR(20) NOT NULL DEFAULT 'completed' CHECK (status IN ('completed', 'returned', 'partially_returned')),
    
    -- Sync
    is_synced BOOLEAN NOT NULL DEFAULT TRUE,          -- false if created offline
    synced_at TIMESTAMPTZ,
    client_id VARCHAR(50),                             -- client-generated ID for offline dedup
    
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_branch ON orders(branch_id);
CREATE INDEX idx_orders_branch_date ON orders(branch_id, created_at);
CREATE INDEX idx_orders_number ON orders(order_number);
CREATE INDEX idx_orders_client_id ON orders(client_id) WHERE client_id IS NOT NULL;
CREATE INDEX idx_orders_sync ON orders(is_synced) WHERE is_synced = FALSE;

-- Order items
CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id),
    product_name VARCHAR(255) NOT NULL,          -- snapshot at time of sale
    product_sku VARCHAR(50) NOT NULL,            -- snapshot
    quantity NUMERIC(15,2) NOT NULL,
    unit_price NUMERIC(15,2) NOT NULL,           -- price before discount
    discount_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    vat_rate NUMERIC(5,2) NOT NULL,              -- snapshot
    vat_included BOOLEAN NOT NULL,               -- snapshot
    vat_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    line_total NUMERIC(15,2) NOT NULL,           -- final line total
    promotion_id UUID REFERENCES promotions(id), -- which promo applied
    promotion_name VARCHAR(255),                  -- snapshot
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_order_items_order ON order_items(order_id);
CREATE INDEX idx_order_items_product ON order_items(product_id);

-- Daily order counter (for numbering reset)
CREATE TABLE order_counters (
    branch_id UUID NOT NULL REFERENCES branches(id),
    order_date DATE NOT NULL,
    last_number INT NOT NULL DEFAULT 0,
    PRIMARY KEY (branch_id, order_date)
);
