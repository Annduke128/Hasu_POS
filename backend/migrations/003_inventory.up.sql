-- Inventory (stock per branch per product)
CREATE TABLE inventory (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    branch_id UUID NOT NULL REFERENCES branches(id) ON DELETE CASCADE,
    quantity NUMERIC(15,2) NOT NULL DEFAULT 0,  -- can be negative
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(product_id, branch_id)
);

CREATE INDEX idx_inventory_branch ON inventory(branch_id);
CREATE INDEX idx_inventory_product ON inventory(product_id);
CREATE INDEX idx_inventory_negative ON inventory(branch_id) WHERE quantity < 0;

-- Inventory adjustments log
CREATE TABLE inventory_adjustments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id),
    branch_id UUID NOT NULL REFERENCES branches(id),
    adjustment_type VARCHAR(20) NOT NULL CHECK (adjustment_type IN ('import', 'adjust', 'sale', 'return')),
    quantity_change NUMERIC(15,2) NOT NULL,  -- positive=add, negative=subtract
    quantity_before NUMERIC(15,2) NOT NULL,
    quantity_after NUMERIC(15,2) NOT NULL,
    reason TEXT,
    reference_id UUID,                        -- order_id or return_id
    reference_type VARCHAR(20),               -- 'order' or 'return'
    created_by UUID REFERENCES accounts(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_inv_adj_product ON inventory_adjustments(product_id);
CREATE INDEX idx_inv_adj_branch ON inventory_adjustments(branch_id);
CREATE INDEX idx_inv_adj_reference ON inventory_adjustments(reference_id) WHERE reference_id IS NOT NULL;
