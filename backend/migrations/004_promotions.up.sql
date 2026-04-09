-- Promotions
CREATE TABLE promotions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    promo_type VARCHAR(20) NOT NULL CHECK (promo_type IN ('supplier', 'store')),
    scope VARCHAR(20) NOT NULL CHECK (scope IN ('product', 'order')),
    discount_type VARCHAR(20) NOT NULL CHECK (discount_type IN ('percentage', 'fixed_amount')),
    discount_value NUMERIC(15,2) NOT NULL,       -- percentage (0-100) or fixed amount
    min_quantity INT,                             -- minimum qty for product-level
    min_order_amount NUMERIC(15,2),               -- minimum order amount for order-level
    branch_id UUID REFERENCES branches(id),       -- NULL = all branches
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,       -- manual toggle
    created_by UUID REFERENCES accounts(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_promotions_active ON promotions(is_active, start_date, end_date);
CREATE INDEX idx_promotions_branch ON promotions(branch_id);

-- Promo rules: which products a promotion applies to
CREATE TABLE promo_rules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    promotion_id UUID NOT NULL REFERENCES promotions(id) ON DELETE CASCADE,
    product_id UUID REFERENCES products(id) ON DELETE CASCADE,  -- NULL = all products (for order-level)
    category VARCHAR(100),                       -- alternative: apply to category
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_promo_rules_promotion ON promo_rules(promotion_id);
CREATE INDEX idx_promo_rules_product ON promo_rules(product_id) WHERE product_id IS NOT NULL;
