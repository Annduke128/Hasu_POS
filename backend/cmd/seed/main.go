package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/annduke/hasu-pos/backend/internal/auth"
	"github.com/annduke/hasu-pos/backend/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close(pool)
	log.Println("Connected to database")

	// Run migrations first
	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}
	if err := db.RunMigrations(pool, migrationsDir); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}
	log.Println("Migrations applied")

	// Seed data
	if err := seedBranches(ctx, pool); err != nil {
		log.Fatalf("seed branches failed: %v", err)
	}

	if err := seedAccounts(ctx, pool); err != nil {
		log.Fatalf("seed accounts failed: %v", err)
	}

	if err := seedProducts(ctx, pool); err != nil {
		log.Fatalf("seed products failed: %v", err)
	}

	if err := seedInventory(ctx, pool); err != nil {
		log.Fatalf("seed inventory failed: %v", err)
	}

	if err := seedPromotions(ctx, pool); err != nil {
		log.Fatalf("seed promotions failed: %v", err)
	}

	log.Println("========================================")
	log.Println("  Seed data created successfully!")
	log.Println("========================================")
	log.Println("")
	log.Println("Login credentials:")
	log.Println("  HQ Admin:       0999999001 / admin123")
	log.Println("  Branch Manager:  0999999002 / manager123")
	log.Println("  Branch Staff:    0999999003 / staff123")
	log.Println("")
	log.Println("Branches:")
	log.Println("  HQ   - Headquarters")
	log.Println("  HN01 - Hà Nội Store 1")
	log.Println("")
	log.Println("Products: 5 sample products with inventory")
	log.Println("Promotions: 3 sample promotions")
}

func seedBranches(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("Seeding branches...")

	branches := []struct {
		code, name, address, phone, timezone string
		isHQ                                 bool
	}{
		{"HQ", "Headquarters", "123 Lý Thường Kiệt, Hoàn Kiếm, Hà Nội", "+84-24-1234-5678", "Asia/Ho_Chi_Minh", true},
		{"HN01", "Hà Nội Store 1", "456 Trần Duy Hưng, Cầu Giấy, Hà Nội", "+84-24-9876-5432", "Asia/Ho_Chi_Minh", false},
	}

	for _, b := range branches {
		_, err := pool.Exec(ctx,
			`INSERT INTO branches (code, name, address, phone, timezone, is_hq)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (code) DO UPDATE SET 
				name = EXCLUDED.name, address = EXCLUDED.address, 
				phone = EXCLUDED.phone, timezone = EXCLUDED.timezone, is_hq = EXCLUDED.is_hq`,
			b.code, b.name, b.address, b.phone, b.timezone, b.isHQ,
		)
		if err != nil {
			return fmt.Errorf("insert branch %s: %w", b.code, err)
		}
		log.Printf("  Branch: %s (%s)", b.code, b.name)
	}
	return nil
}

func seedAccounts(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("Seeding accounts...")

	// Get branch IDs
	var hqID, hn01ID string
	if err := pool.QueryRow(ctx, `SELECT id FROM branches WHERE code = 'HQ'`).Scan(&hqID); err != nil {
		return fmt.Errorf("get HQ branch ID: %w", err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM branches WHERE code = 'HN01'`).Scan(&hn01ID); err != nil {
		return fmt.Errorf("get HN01 branch ID: %w", err)
	}

	accounts := []struct {
		phone, password, fullName, role, branchID string
	}{
		{"0999999001", "admin123", "HQ Admin", "hq_admin", hqID},
		{"0999999002", "manager123", "Hà Nội Manager", "branch_manager", hn01ID},
		{"0999999003", "staff123", "Hà Nội Staff", "branch_staff", hn01ID},
	}

	for _, a := range accounts {
		hash, err := auth.HashPassword(a.password)
		if err != nil {
			return fmt.Errorf("hash password for %s: %w", a.phone, err)
		}

		_, err = pool.Exec(ctx,
			`INSERT INTO accounts (phone, password_hash, full_name, role, branch_id, is_active)
			 VALUES ($1, $2, $3, $4, $5, TRUE)
			 ON CONFLICT (phone) DO UPDATE SET 
				password_hash = EXCLUDED.password_hash, full_name = EXCLUDED.full_name,
				role = EXCLUDED.role, branch_id = EXCLUDED.branch_id, is_active = TRUE`,
			a.phone, hash, a.fullName, a.role, a.branchID,
		)
		if err != nil {
			return fmt.Errorf("insert account %s: %w", a.phone, err)
		}
		log.Printf("  Account: %s (%s / %s)", a.fullName, a.phone, a.role)
	}
	return nil
}

func seedProducts(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("Seeding products...")

	products := []struct {
		sku, barcode, name, category, unit string
		basePrice, costPrice, vatRate      float64
		vatIncluded                        bool
	}{
		{"HQ001", "1234567890001", "Cà phê Latte", "Đồ uống", "ly", 45000, 25000, 10, true},
		{"HQ002", "1234567890002", "Cà phê Mocha", "Đồ uống", "ly", 50000, 28000, 10, true},
		{"HQ003", "1234567890003", "Trà xanh", "Đồ uống", "ly", 35000, 18000, 8, true},
		{"HQ004", "1234567890004", "Croissant", "Bánh", "cái", 25000, 12000, 10, true},
		{"HQ005", "1234567890005", "Sandwich", "Bánh", "cái", 45000, 22000, 10, true},
	}

	for _, p := range products {
		_, err := pool.Exec(ctx,
			`INSERT INTO products (sku, barcode, name, category, unit, base_price, cost_price, vat_rate, vat_included, is_active)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, TRUE)
			 ON CONFLICT (sku) DO UPDATE SET 
				barcode = EXCLUDED.barcode, name = EXCLUDED.name, category = EXCLUDED.category,
				unit = EXCLUDED.unit, base_price = EXCLUDED.base_price, cost_price = EXCLUDED.cost_price,
				vat_rate = EXCLUDED.vat_rate, vat_included = EXCLUDED.vat_included, is_active = TRUE`,
			p.sku, p.barcode, p.name, p.category, p.unit, p.basePrice, p.costPrice, p.vatRate, p.vatIncluded,
		)
		if err != nil {
			return fmt.Errorf("insert product %s: %w", p.sku, err)
		}
		log.Printf("  Product: %s - %s (%.0fđ)", p.sku, p.name, p.basePrice)
	}
	return nil
}

func seedInventory(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("Seeding inventory...")

	// Get branch IDs
	var hqID, hn01ID string
	if err := pool.QueryRow(ctx, `SELECT id FROM branches WHERE code = 'HQ'`).Scan(&hqID); err != nil {
		return fmt.Errorf("get HQ branch: %w", err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM branches WHERE code = 'HN01'`).Scan(&hn01ID); err != nil {
		return fmt.Errorf("get HN01 branch: %w", err)
	}

	// Get product IDs
	type productRef struct {
		id, sku string
	}
	rows, err := pool.Query(ctx, `SELECT id, sku FROM products WHERE sku LIKE 'HQ%' ORDER BY sku`)
	if err != nil {
		return fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var products []productRef
	for rows.Next() {
		var p productRef
		if err := rows.Scan(&p.id, &p.sku); err != nil {
			return fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}

	// HQ stock quantities
	hqQty := map[string]float64{
		"HQ001": 100, "HQ002": 100, "HQ003": 80, "HQ004": 50, "HQ005": 30,
	}
	// Branch stock quantities
	brQty := map[string]float64{
		"HQ001": 50, "HQ002": 50, "HQ003": 40, "HQ004": 25, "HQ005": 20,
	}

	for _, p := range products {
		// HQ inventory
		if qty, ok := hqQty[p.sku]; ok {
			_, err := pool.Exec(ctx,
				`INSERT INTO inventory (product_id, branch_id, quantity)
				 VALUES ($1, $2, $3)
				 ON CONFLICT (product_id, branch_id) DO UPDATE SET quantity = EXCLUDED.quantity`,
				p.id, hqID, qty,
			)
			if err != nil {
				return fmt.Errorf("insert inventory HQ/%s: %w", p.sku, err)
			}
		}

		// HN01 inventory
		if qty, ok := brQty[p.sku]; ok {
			_, err := pool.Exec(ctx,
				`INSERT INTO inventory (product_id, branch_id, quantity)
				 VALUES ($1, $2, $3)
				 ON CONFLICT (product_id, branch_id) DO UPDATE SET quantity = EXCLUDED.quantity`,
				p.id, hn01ID, qty,
			)
			if err != nil {
				return fmt.Errorf("insert inventory HN01/%s: %w", p.sku, err)
			}
		}
	}

	log.Printf("  Inventory: %d products x 2 branches", len(products))
	return nil
}

func seedPromotions(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("Seeding promotions...")

	// Get HN01 branch ID for branch-specific promo
	var hn01ID string
	if err := pool.QueryRow(ctx, `SELECT id FROM branches WHERE code = 'HN01'`).Scan(&hn01ID); err != nil {
		return fmt.Errorf("get HN01 branch: %w", err)
	}

	now := time.Now()
	promos := []struct {
		code, name, promoType, scope, discountType string
		discountValue                              float64
		branchID                                   *string
		startDate, endDate                         time.Time
	}{
		{"SUP01", "Supplier Promo 10%", "supplier", "product", "percentage", 10, nil, now, now.AddDate(0, 1, 0)},
		{"STORE01", "Flash Sale 15%", "store", "order", "percentage", 15, nil, now, now.AddDate(0, 0, 7)},
		{"STORE02", "HN01 Special 20%", "store", "product", "percentage", 20, &hn01ID, now, now.AddDate(0, 0, 14)},
	}

	for _, p := range promos {
		_, err := pool.Exec(ctx,
			`INSERT INTO promotions (code, name, promo_type, scope, discount_type, discount_value, branch_id, start_date, end_date, is_active)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, TRUE)
			 ON CONFLICT (code) DO UPDATE SET 
				name = EXCLUDED.name, promo_type = EXCLUDED.promo_type, scope = EXCLUDED.scope,
				discount_type = EXCLUDED.discount_type, discount_value = EXCLUDED.discount_value,
				branch_id = EXCLUDED.branch_id, start_date = EXCLUDED.start_date, 
				end_date = EXCLUDED.end_date, is_active = TRUE`,
			p.code, p.name, p.promoType, p.scope, p.discountType, p.discountValue, p.branchID, p.startDate, p.endDate,
		)
		if err != nil {
			return fmt.Errorf("insert promotion %s: %w", p.code, err)
		}
		log.Printf("  Promotion: %s - %s (%.0f%% %s)", p.code, p.name, p.discountValue, p.scope)
	}

	// Add promo rules for product-level promotions
	// SUP01 and STORE02 apply to specific products
	for _, promoCode := range []string{"SUP01", "STORE02"} {
		var promoID string
		if err := pool.QueryRow(ctx, `SELECT id FROM promotions WHERE code = $1`, promoCode).Scan(&promoID); err != nil {
			continue
		}

		// Apply to all products
		prodRows, err := pool.Query(ctx, `SELECT id FROM products WHERE is_active = TRUE`)
		if err != nil {
			continue
		}
		defer prodRows.Close()

		for prodRows.Next() {
			var productID string
			if err := prodRows.Scan(&productID); err != nil {
				continue
			}
			_, _ = pool.Exec(ctx,
				`INSERT INTO promo_rules (promotion_id, product_id)
				 VALUES ($1, $2)
				 ON CONFLICT DO NOTHING`,
				promoID, productID,
			)
		}
	}

	log.Println("  Promo rules: applied to all products")
	return nil
}
