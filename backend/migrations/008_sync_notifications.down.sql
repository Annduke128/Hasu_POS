-- Drop triggers first
DROP TRIGGER IF EXISTS update_einvoice_updated_at ON e_invoice_previews;
DROP TRIGGER IF EXISTS update_sku_conflicts_updated_at ON sku_conflicts;
DROP TRIGGER IF EXISTS update_returns_updated_at ON returns;
DROP TRIGGER IF EXISTS update_orders_updated_at ON orders;
DROP TRIGGER IF EXISTS update_promotions_updated_at ON promotions;
DROP TRIGGER IF EXISTS update_inventory_updated_at ON inventory;
DROP TRIGGER IF EXISTS update_branch_prices_updated_at ON branch_prices;
DROP TRIGGER IF EXISTS update_products_updated_at ON products;
DROP TRIGGER IF EXISTS update_accounts_updated_at ON accounts;
DROP TRIGGER IF EXISTS update_branches_updated_at ON branches;
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS sync_queue CASCADE;
