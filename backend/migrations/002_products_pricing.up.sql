-- Products table (SKU catalog)
CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    sku VARCHAR(50) NOT NULL UNIQUE,
    barcode VARCHAR(50),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100),
    unit VARCHAR(50) NOT NULL DEFAULT 'cái',    -- unit of measure
    base_price NUMERIC(15,2) NOT NULL DEFAULT 0, -- default price
    cost_price NUMERIC(15,2) NOT NULL DEFAULT 0,
    vat_rate NUMERIC(5,2) NOT NULL DEFAULT 10,   -- 8 or 10 (%)
    vat_included BOOLEAN NOT NULL DEFAULT TRUE,   -- price includes VAT or not
    owner_type VARCHAR(10) NOT NULL DEFAULT 'hq' CHECK (owner_type IN ('hq', 'local')),
    owner_branch_id UUID REFERENCES branches(id), -- NULL for HQ-owned, branch_id for local
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    image_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_products_sku ON products(sku);
CREATE INDEX idx_products_barcode ON products(barcode) WHERE barcode IS NOT NULL;
CREATE INDEX idx_products_owner ON products(owner_type, owner_branch_id);

-- Branch price overrides
CREATE TABLE branch_prices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    branch_id UUID NOT NULL REFERENCES branches(id) ON DELETE CASCADE,
    price NUMERIC(15,2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(product_id, branch_id)
);

CREATE INDEX idx_branch_prices_branch ON branch_prices(branch_id);
CREATE INDEX idx_branch_prices_product ON branch_prices(product_id);
