-- Returns
CREATE TABLE returns (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    return_number VARCHAR(30) NOT NULL UNIQUE,    -- RT-BRANCH-YYYYMMDD-XXXX
    order_id UUID NOT NULL REFERENCES orders(id),
    branch_id UUID NOT NULL REFERENCES branches(id),
    created_by UUID NOT NULL REFERENCES accounts(id),
    
    -- Amounts (what is being refunded)
    subtotal NUMERIC(15,2) NOT NULL DEFAULT 0,
    discount_adjustment NUMERIC(15,2) NOT NULL DEFAULT 0, -- promo recalc diff
    vat_adjustment NUMERIC(15,2) NOT NULL DEFAULT 0,
    refund_amount NUMERIC(15,2) NOT NULL DEFAULT 0,       -- total refund
    
    -- Refund method
    refund_method VARCHAR(20) NOT NULL CHECK (refund_method IN ('cash', 'transfer', 'card')),
    
    reason TEXT,
    
    -- Sync
    is_synced BOOLEAN NOT NULL DEFAULT TRUE,
    synced_at TIMESTAMPTZ,
    client_id VARCHAR(50),
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_returns_order ON returns(order_id);
CREATE INDEX idx_returns_branch ON returns(branch_id);
CREATE INDEX idx_returns_sync ON returns(is_synced) WHERE is_synced = FALSE;

-- Return items
CREATE TABLE return_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    return_id UUID NOT NULL REFERENCES returns(id) ON DELETE CASCADE,
    order_item_id UUID NOT NULL REFERENCES order_items(id),
    product_id UUID NOT NULL REFERENCES products(id),
    quantity NUMERIC(15,2) NOT NULL,               -- qty being returned
    unit_price NUMERIC(15,2) NOT NULL,             -- snapshot from order item
    refund_amount NUMERIC(15,2) NOT NULL,          -- line refund
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_return_items_return ON return_items(return_id);
CREATE INDEX idx_return_items_order_item ON return_items(order_item_id);

-- Return counter (for numbering)
CREATE TABLE return_counters (
    branch_id UUID NOT NULL REFERENCES branches(id),
    return_date DATE NOT NULL,
    last_number INT NOT NULL DEFAULT 0,
    PRIMARY KEY (branch_id, return_date)
);
