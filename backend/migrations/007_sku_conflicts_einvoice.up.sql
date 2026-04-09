-- SKU Conflicts (branch override HQ product → conflict)
CREATE TABLE sku_conflicts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id),
    branch_id UUID NOT NULL REFERENCES branches(id),
    conflict_type VARCHAR(20) NOT NULL CHECK (conflict_type IN ('override', 'new_local')),
    
    -- Override data (what branch wants to change)
    override_data JSONB NOT NULL DEFAULT '{}',     -- fields being overridden
    original_data JSONB NOT NULL DEFAULT '{}',     -- original HQ data snapshot
    
    -- Resolution
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'force_overwritten')),
    resolved_by UUID REFERENCES accounts(id),
    resolved_at TIMESTAMPTZ,
    resolution_note TEXT,
    
    created_by UUID REFERENCES accounts(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sku_conflicts_product ON sku_conflicts(product_id);
CREATE INDEX idx_sku_conflicts_branch ON sku_conflicts(branch_id);
CREATE INDEX idx_sku_conflicts_status ON sku_conflicts(status) WHERE status = 'pending';

-- E-Invoice Previews (mock)
CREATE TABLE e_invoice_previews (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id),
    branch_id UUID NOT NULL REFERENCES branches(id),
    
    -- Invoice data
    invoice_number VARCHAR(50),
    buyer_name VARCHAR(255) NOT NULL DEFAULT 'Khách lẻ',
    buyer_tax_code VARCHAR(20),
    buyer_address TEXT,
    
    -- Content snapshot
    invoice_data JSONB NOT NULL DEFAULT '{}',      -- full invoice snapshot
    
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'previewed')),
    
    created_by UUID REFERENCES accounts(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_einvoice_order ON e_invoice_previews(order_id);
CREATE INDEX idx_einvoice_branch ON e_invoice_previews(branch_id);
