package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProductNotFound  = errors.New("product not found")
	ErrDuplicateSKU     = errors.New("SKU already exists")
	ErrInvalidVATRate   = errors.New("VAT rate must be 8 or 10")
	ErrInvalidOwnerType = errors.New("owner_type must be 'hq' or 'local'")
	ErrMissingBranchID  = errors.New("owner_branch_id required for local products")
)

// Service handles product and pricing operations
type Service struct {
	db *pgxpool.Pool
}

// NewService creates a new catalog service
func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// CreateProduct creates a new product
func (s *Service) CreateProduct(ctx context.Context, req CreateProductRequest) (*Product, error) {
	// Validate
	if req.VATRate != 8 && req.VATRate != 10 {
		return nil, ErrInvalidVATRate
	}
	if req.OwnerType != "hq" && req.OwnerType != "local" {
		return nil, ErrInvalidOwnerType
	}
	if req.OwnerType == "local" && (req.OwnerBranchID == nil || *req.OwnerBranchID == "") {
		return nil, ErrMissingBranchID
	}

	if req.Unit == "" {
		req.Unit = "cái"
	}

	var p Product
	err := s.db.QueryRow(ctx, `
		INSERT INTO products (sku, barcode, name, description, category, unit, base_price, cost_price, vat_rate, vat_included, owner_type, owner_branch_id, image_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, sku, barcode, name, description, category, unit, base_price, cost_price, vat_rate, vat_included, owner_type, owner_branch_id, is_active, image_url, created_at, updated_at
	`, req.SKU, req.Barcode, req.Name, req.Description, req.Category, req.Unit,
		req.BasePrice, req.CostPrice, req.VATRate, req.VATIncluded, req.OwnerType, req.OwnerBranchID, req.ImageURL,
	).Scan(&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.Category, &p.Unit,
		&p.BasePrice, &p.CostPrice, &p.VATRate, &p.VATIncluded, &p.OwnerType, &p.OwnerBranchID,
		&p.IsActive, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") && strings.Contains(err.Error(), "products_sku_key") {
			return nil, ErrDuplicateSKU
		}
		return nil, fmt.Errorf("create product: %w", err)
	}
	return &p, nil
}

// GetProduct retrieves a product by ID
func (s *Service) GetProduct(ctx context.Context, productID string) (*Product, error) {
	var p Product
	err := s.db.QueryRow(ctx, `
		SELECT id, sku, barcode, name, description, category, unit, base_price, cost_price, vat_rate, vat_included, owner_type, owner_branch_id, is_active, image_url, created_at, updated_at
		FROM products WHERE id = $1
	`, productID).Scan(&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.Category, &p.Unit,
		&p.BasePrice, &p.CostPrice, &p.VATRate, &p.VATIncluded, &p.OwnerType, &p.OwnerBranchID,
		&p.IsActive, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("get product: %w", err)
	}
	return &p, nil
}

// GetProductByBarcode retrieves a product by barcode
func (s *Service) GetProductByBarcode(ctx context.Context, barcode string) (*Product, error) {
	var p Product
	err := s.db.QueryRow(ctx, `
		SELECT id, sku, barcode, name, description, category, unit, base_price, cost_price, vat_rate, vat_included, owner_type, owner_branch_id, is_active, image_url, created_at, updated_at
		FROM products WHERE barcode = $1
	`, barcode).Scan(&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.Category, &p.Unit,
		&p.BasePrice, &p.CostPrice, &p.VATRate, &p.VATIncluded, &p.OwnerType, &p.OwnerBranchID,
		&p.IsActive, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("get product by barcode: %w", err)
	}
	return &p, nil
}

// UpdateProduct updates a product
func (s *Service) UpdateProduct(ctx context.Context, productID string, req UpdateProductRequest) (*Product, error) {
	// Build dynamic SET clause
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if req.SKU != nil {
		setClauses = append(setClauses, fmt.Sprintf("sku = $%d", argIdx))
		args = append(args, *req.SKU)
		argIdx++
	}
	if req.Barcode != nil {
		setClauses = append(setClauses, fmt.Sprintf("barcode = $%d", argIdx))
		args = append(args, *req.Barcode)
		argIdx++
	}
	if req.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
		argIdx++
	}
	if req.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *req.Description)
		argIdx++
	}
	if req.Category != nil {
		setClauses = append(setClauses, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, *req.Category)
		argIdx++
	}
	if req.Unit != nil {
		setClauses = append(setClauses, fmt.Sprintf("unit = $%d", argIdx))
		args = append(args, *req.Unit)
		argIdx++
	}
	if req.BasePrice != nil {
		setClauses = append(setClauses, fmt.Sprintf("base_price = $%d", argIdx))
		args = append(args, *req.BasePrice)
		argIdx++
	}
	if req.CostPrice != nil {
		setClauses = append(setClauses, fmt.Sprintf("cost_price = $%d", argIdx))
		args = append(args, *req.CostPrice)
		argIdx++
	}
	if req.VATRate != nil {
		if *req.VATRate != 8 && *req.VATRate != 10 {
			return nil, ErrInvalidVATRate
		}
		setClauses = append(setClauses, fmt.Sprintf("vat_rate = $%d", argIdx))
		args = append(args, *req.VATRate)
		argIdx++
	}
	if req.VATIncluded != nil {
		setClauses = append(setClauses, fmt.Sprintf("vat_included = $%d", argIdx))
		args = append(args, *req.VATIncluded)
		argIdx++
	}
	if req.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *req.IsActive)
		argIdx++
	}
	if req.ImageURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("image_url = $%d", argIdx))
		args = append(args, *req.ImageURL)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.GetProduct(ctx, productID)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, productID)

	query := fmt.Sprintf(`
		UPDATE products SET %s WHERE id = $%d
		RETURNING id, sku, barcode, name, description, category, unit, base_price, cost_price, vat_rate, vat_included, owner_type, owner_branch_id, is_active, image_url, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var p Product
	err := s.db.QueryRow(ctx, query, args...).Scan(
		&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.Category, &p.Unit,
		&p.BasePrice, &p.CostPrice, &p.VATRate, &p.VATIncluded, &p.OwnerType, &p.OwnerBranchID,
		&p.IsActive, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		if strings.Contains(err.Error(), "duplicate key") && strings.Contains(err.Error(), "products_sku_key") {
			return nil, ErrDuplicateSKU
		}
		return nil, fmt.Errorf("update product: %w", err)
	}
	return &p, nil
}

// DeleteProduct soft-deletes a product by setting is_active=false
func (s *Service) DeleteProduct(ctx context.Context, productID string) error {
	tag, err := s.db.Exec(ctx, `UPDATE products SET is_active = FALSE, updated_at = NOW() WHERE id = $1`, productID)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// ListProducts lists products with filtering and pagination
// For branch users: shows HQ products + branch's own local products
// Includes branch-specific pricing
func (s *Service) ListProducts(ctx context.Context, params ProductListParams) (*ProductListResponse, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	whereClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	// Branch visibility: HQ products + branch's local products
	if params.BranchID != "" {
		whereClauses = append(whereClauses, fmt.Sprintf(
			"(p.owner_type = 'hq' OR (p.owner_type = 'local' AND p.owner_branch_id = $%d))", argIdx))
		args = append(args, params.BranchID)
		argIdx++
	}

	// Search (SKU, barcode, or name)
	if params.Search != "" {
		search := "%" + strings.ToLower(params.Search) + "%"
		whereClauses = append(whereClauses, fmt.Sprintf(
			"(LOWER(p.sku) LIKE $%d OR LOWER(p.name) LIKE $%d OR p.barcode LIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, search)
		argIdx++
	}

	// Category filter
	if params.Category != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("p.category = $%d", argIdx))
		args = append(args, params.Category)
		argIdx++
	}

	// Active filter
	if params.Active != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("p.is_active = $%d", argIdx))
		args = append(args, *params.Active)
		argIdx++
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products p %s", whereSQL)
	var total int
	err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("count products: %w", err)
	}

	// Fetch products with branch price LEFT JOIN
	offset := (params.Page - 1) * params.PageSize

	// Build the query with branch_prices join
	var selectQuery string
	if params.BranchID != "" {
		branchIDArgIdx := argIdx
		args = append(args, params.BranchID)
		argIdx++

		selectQuery = fmt.Sprintf(`
			SELECT p.id, p.sku, p.barcode, p.name, p.description, p.category, p.unit,
				p.base_price, p.cost_price, p.vat_rate, p.vat_included, p.owner_type, p.owner_branch_id,
				p.is_active, p.image_url, p.created_at, p.updated_at,
				bp.price as branch_price
			FROM products p
			LEFT JOIN branch_prices bp ON bp.product_id = p.id AND bp.branch_id = $%d
			%s
			ORDER BY p.name ASC
			LIMIT $%d OFFSET $%d
		`, branchIDArgIdx, whereSQL, argIdx, argIdx+1)
	} else {
		selectQuery = fmt.Sprintf(`
			SELECT p.id, p.sku, p.barcode, p.name, p.description, p.category, p.unit,
				p.base_price, p.cost_price, p.vat_rate, p.vat_included, p.owner_type, p.owner_branch_id,
				p.is_active, p.image_url, p.created_at, p.updated_at,
				NULL::numeric as branch_price
			FROM products p
			%s
			ORDER BY p.name ASC
			LIMIT $%d OFFSET $%d
		`, whereSQL, argIdx, argIdx+1)
	}
	args = append(args, params.PageSize, offset)

	rows, err := s.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := []ProductWithPrice{}
	for rows.Next() {
		var p Product
		var branchPrice *float64
		err := rows.Scan(&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.Category, &p.Unit,
			&p.BasePrice, &p.CostPrice, &p.VATRate, &p.VATIncluded, &p.OwnerType, &p.OwnerBranchID,
			&p.IsActive, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt, &branchPrice)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}

		pwp := ProductWithPrice{
			Product:     p,
			BranchPrice: branchPrice,
		}

		// Calculate effective price
		if branchPrice != nil {
			pwp.EffectivePrice = *branchPrice
		} else {
			pwp.EffectivePrice = p.BasePrice
		}

		// Calculate VAT breakdown
		pwp.PriceExVAT, pwp.PriceIncVAT, pwp.VATAmount = CalculateVAT(pwp.EffectivePrice, p.VATRate, p.VATIncluded)

		products = append(products, pwp)
	}

	return &ProductListResponse{
		Products: products,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// GetProductWithPrice retrieves a single product with branch pricing and VAT breakdown
func (s *Service) GetProductWithPrice(ctx context.Context, productID, branchID string) (*ProductWithPrice, error) {
	var p Product
	var branchPrice *float64

	query := `
		SELECT p.id, p.sku, p.barcode, p.name, p.description, p.category, p.unit,
			p.base_price, p.cost_price, p.vat_rate, p.vat_included, p.owner_type, p.owner_branch_id,
			p.is_active, p.image_url, p.created_at, p.updated_at,
			bp.price as branch_price
		FROM products p
		LEFT JOIN branch_prices bp ON bp.product_id = p.id AND bp.branch_id = $2
		WHERE p.id = $1
	`
	err := s.db.QueryRow(ctx, query, productID, branchID).Scan(
		&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.Category, &p.Unit,
		&p.BasePrice, &p.CostPrice, &p.VATRate, &p.VATIncluded, &p.OwnerType, &p.OwnerBranchID,
		&p.IsActive, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt, &branchPrice)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("get product with price: %w", err)
	}

	pwp := &ProductWithPrice{
		Product:     p,
		BranchPrice: branchPrice,
	}

	if branchPrice != nil {
		pwp.EffectivePrice = *branchPrice
	} else {
		pwp.EffectivePrice = p.BasePrice
	}

	pwp.PriceExVAT, pwp.PriceIncVAT, pwp.VATAmount = CalculateVAT(pwp.EffectivePrice, p.VATRate, p.VATIncluded)

	return pwp, nil
}

// SetBranchPrice sets or updates a branch-specific price override
func (s *Service) SetBranchPrice(ctx context.Context, productID, branchID string, price float64) (*BranchPrice, error) {
	// Verify product exists
	_, err := s.GetProduct(ctx, productID)
	if err != nil {
		return nil, err
	}

	var bp BranchPrice
	err = s.db.QueryRow(ctx, `
		INSERT INTO branch_prices (product_id, branch_id, price)
		VALUES ($1, $2, $3)
		ON CONFLICT (product_id, branch_id)
		DO UPDATE SET price = $3, updated_at = NOW()
		RETURNING id, product_id, branch_id, price, created_at, updated_at
	`, productID, branchID, price).Scan(&bp.ID, &bp.ProductID, &bp.BranchID, &bp.Price, &bp.CreatedAt, &bp.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("set branch price: %w", err)
	}
	return &bp, nil
}

// GetBranchPrice gets the branch-specific price for a product
func (s *Service) GetBranchPrice(ctx context.Context, productID, branchID string) (*BranchPrice, error) {
	var bp BranchPrice
	err := s.db.QueryRow(ctx, `
		SELECT id, product_id, branch_id, price, created_at, updated_at
		FROM branch_prices WHERE product_id = $1 AND branch_id = $2
	`, productID, branchID).Scan(&bp.ID, &bp.ProductID, &bp.BranchID, &bp.Price, &bp.CreatedAt, &bp.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // No override = use base price
		}
		return nil, fmt.Errorf("get branch price: %w", err)
	}
	return &bp, nil
}

// DeleteBranchPrice removes a branch-specific price override
func (s *Service) DeleteBranchPrice(ctx context.Context, productID, branchID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM branch_prices WHERE product_id = $1 AND branch_id = $2`, productID, branchID)
	if err != nil {
		return fmt.Errorf("delete branch price: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// LookupByBarcode searches for a product by barcode and returns it with branch pricing
func (s *Service) LookupByBarcode(ctx context.Context, barcode, branchID string) (*ProductWithPrice, error) {
	p, err := s.GetProductByBarcode(ctx, barcode)
	if err != nil {
		return nil, err
	}
	return s.GetProductWithPrice(ctx, p.ID, branchID)
}
