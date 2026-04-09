package inventory

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInventoryNotFound = errors.New("inventory not found")
	ErrProductNotFound   = errors.New("product not found")
)

// Service handles inventory operations
type Service struct {
	db *pgxpool.Pool
}

// NewService creates a new inventory service
func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

type queryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func productExists(ctx context.Context, q queryRower, productID string) (bool, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT id FROM products WHERE id = $1`, productID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func nullableString(val string) interface{} {
	if val == "" {
		return nil
	}
	return val
}

func upsertInventoryTx(ctx context.Context, tx pgx.Tx, productID, branchID string, quantity float64, existingID string) (*Inventory, error) {
	var inv Inventory
	if existingID != "" {
		err := tx.QueryRow(ctx, `
			UPDATE inventory SET quantity = $1, updated_at = NOW()
			WHERE id = $2
			RETURNING id, product_id, branch_id, quantity, created_at, updated_at
		`, quantity, existingID).Scan(&inv.ID, &inv.ProductID, &inv.BranchID, &inv.Quantity, &inv.CreatedAt, &inv.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("update inventory: %w", err)
		}
		return &inv, nil
	}

	err := tx.QueryRow(ctx, `
		INSERT INTO inventory (product_id, branch_id, quantity)
		VALUES ($1, $2, $3)
		RETURNING id, product_id, branch_id, quantity, created_at, updated_at
	`, productID, branchID, quantity).Scan(&inv.ID, &inv.ProductID, &inv.BranchID, &inv.Quantity, &inv.CreatedAt, &inv.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert inventory: %w", err)
	}
	return &inv, nil
}

// GetStock returns inventory for a product at a branch (virtual zero if missing)
func (s *Service) GetStock(ctx context.Context, productID, branchID string) (*Inventory, error) {
	var inv Inventory
	err := s.db.QueryRow(ctx, `
		SELECT id, product_id, branch_id, quantity, created_at, updated_at
		FROM inventory WHERE product_id = $1 AND branch_id = $2
	`, productID, branchID).Scan(&inv.ID, &inv.ProductID, &inv.BranchID, &inv.Quantity, &inv.CreatedAt, &inv.UpdatedAt)
	if err == nil {
		return &inv, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		exists, err := productExists(ctx, s.db, productID)
		if err != nil {
			return nil, fmt.Errorf("check product: %w", err)
		}
		if !exists {
			return nil, ErrProductNotFound
		}
		now := time.Now()
		return &Inventory{
			ID:        "",
			ProductID: productID,
			BranchID:  branchID,
			Quantity:  0,
			CreatedAt: now,
			UpdatedAt: now,
		}, nil
	}
	return nil, fmt.Errorf("get stock: %w", err)
}

// AdjustStock applies a manual stock adjustment
func (s *Service) AdjustStock(ctx context.Context, productID, branchID, accountID string, req AdjustStockRequest) (*Inventory, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var existingID string
	var currentQty float64
	err = tx.QueryRow(ctx, `
		SELECT id, quantity FROM inventory
		WHERE product_id = $1 AND branch_id = $2
		FOR UPDATE
	`, productID, branchID).Scan(&existingID, &currentQty)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			exists, err := productExists(ctx, tx, productID)
			if err != nil {
				return nil, fmt.Errorf("check product: %w", err)
			}
			if !exists {
				return nil, ErrProductNotFound
			}
			currentQty = 0
			existingID = ""
		} else {
			return nil, fmt.Errorf("get inventory: %w", err)
		}
	}

	newQty := currentQty + req.QuantityChange
	inv, err := upsertInventoryTx(ctx, tx, productID, branchID, newQty, existingID)
	if err != nil {
		return nil, err
	}

	createdBy := nullableString(accountID)
	_, err = tx.Exec(ctx, `
		INSERT INTO inventory_adjustments (product_id, branch_id, adjustment_type, quantity_change, quantity_before, quantity_after, reason, created_by)
		VALUES ($1, $2, 'adjust', $3, $4, $5, $6, $7)
	`, productID, branchID, req.QuantityChange, currentQty, newQty, req.Reason, createdBy)
	if err != nil {
		return nil, fmt.Errorf("insert adjustment: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return inv, nil
}

// ImportStock bulk imports initial stock for a branch
func (s *Service) ImportStock(ctx context.Context, branchID, accountID string, req ImportStockRequest) ([]Inventory, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	imported := make([]Inventory, 0, len(req.Items))
	for _, item := range req.Items {
		var existingID string
		var currentQty float64
		err = tx.QueryRow(ctx, `
			SELECT id, quantity FROM inventory
			WHERE product_id = $1 AND branch_id = $2
			FOR UPDATE
		`, item.ProductID, branchID).Scan(&existingID, &currentQty)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				exists, err := productExists(ctx, tx, item.ProductID)
				if err != nil {
					return nil, fmt.Errorf("check product: %w", err)
				}
				if !exists {
					return nil, ErrProductNotFound
				}
				currentQty = 0
				existingID = ""
			} else {
				return nil, fmt.Errorf("get inventory: %w", err)
			}
		}

		newQty := item.Quantity
		inv, err := upsertInventoryTx(ctx, tx, item.ProductID, branchID, newQty, existingID)
		if err != nil {
			return nil, err
		}

		createdBy := nullableString(accountID)
		_, err = tx.Exec(ctx, `
			INSERT INTO inventory_adjustments (product_id, branch_id, adjustment_type, quantity_change, quantity_before, quantity_after, created_by)
			VALUES ($1, $2, 'import', $3, $4, $5, $6)
		`, item.ProductID, branchID, newQty-currentQty, currentQty, newQty, createdBy)
		if err != nil {
			return nil, fmt.Errorf("insert adjustment: %w", err)
		}

		imported = append(imported, *inv)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return imported, nil
}

// DecrementStock reduces stock for a sale, returns negative warning if below zero
func (s *Service) DecrementStock(ctx context.Context, productID, branchID string, quantity float64, orderID string, accountID string) (*Inventory, bool, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	inv, wentNegative, err := s.decrementStockInternal(ctx, tx, productID, branchID, quantity, orderID, accountID)
	if err != nil {
		return nil, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit tx: %w", err)
	}

	return inv, wentNegative, nil
}

// DecrementStockTx reduces stock within an existing transaction (used by orders)
func (s *Service) DecrementStockTx(ctx context.Context, tx pgx.Tx, productID, branchID string, quantity float64, orderID string, accountID string) (*Inventory, bool, error) {
	return s.decrementStockInternal(ctx, tx, productID, branchID, quantity, orderID, accountID)
}

// decrementStockInternal is the shared implementation for DecrementStock and DecrementStockTx
func (s *Service) decrementStockInternal(ctx context.Context, tx pgx.Tx, productID, branchID string, quantity float64, orderID string, accountID string) (*Inventory, bool, error) {

	var existingID string
	var currentQty float64
	err := tx.QueryRow(ctx, `
		SELECT id, quantity FROM inventory
		WHERE product_id = $1 AND branch_id = $2
		FOR UPDATE
	`, productID, branchID).Scan(&existingID, &currentQty)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			exists, err := productExists(ctx, tx, productID)
			if err != nil {
				return nil, false, fmt.Errorf("check product: %w", err)
			}
			if !exists {
				return nil, false, ErrProductNotFound
			}
			currentQty = 0
			existingID = ""
		} else {
			return nil, false, fmt.Errorf("get inventory: %w", err)
		}
	}

	newQty := currentQty - quantity
	inv, err := upsertInventoryTx(ctx, tx, productID, branchID, newQty, existingID)
	if err != nil {
		return nil, false, err
	}

	createdBy := nullableString(accountID)
	referenceID := nullableString(orderID)
	var referenceType interface{}
	if orderID != "" {
		referenceType = "order"
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO inventory_adjustments (product_id, branch_id, adjustment_type, quantity_change, quantity_before, quantity_after, reference_id, reference_type, created_by)
		VALUES ($1, $2, 'sale', $3, $4, $5, $6, $7, $8)
	`, productID, branchID, -quantity, currentQty, newQty, referenceID, referenceType, createdBy)
	if err != nil {
		return nil, false, fmt.Errorf("insert adjustment: %w", err)
	}

	return inv, newQty < 0, nil
}

// IncrementStock increases stock for a return
func (s *Service) IncrementStock(ctx context.Context, productID, branchID string, quantity float64, returnID string, accountID string) (*Inventory, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	inv, err := s.incrementStockInternal(ctx, tx, productID, branchID, quantity, returnID, accountID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return inv, nil
}

// IncrementStockTx increases stock within an existing transaction (used by returns)
func (s *Service) IncrementStockTx(ctx context.Context, tx pgx.Tx, productID, branchID string, quantity float64, returnID string, accountID string) (*Inventory, error) {
	return s.incrementStockInternal(ctx, tx, productID, branchID, quantity, returnID, accountID)
}

// incrementStockInternal is the shared implementation for IncrementStock and IncrementStockTx
func (s *Service) incrementStockInternal(ctx context.Context, tx pgx.Tx, productID, branchID string, quantity float64, returnID string, accountID string) (*Inventory, error) {
	var existingID string
	var currentQty float64
	err := tx.QueryRow(ctx, `
		SELECT id, quantity FROM inventory
		WHERE product_id = $1 AND branch_id = $2
		FOR UPDATE
	`, productID, branchID).Scan(&existingID, &currentQty)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			exists, err := productExists(ctx, tx, productID)
			if err != nil {
				return nil, fmt.Errorf("check product: %w", err)
			}
			if !exists {
				return nil, ErrProductNotFound
			}
			currentQty = 0
			existingID = ""
		} else {
			return nil, fmt.Errorf("get inventory: %w", err)
		}
	}

	newQty := currentQty + quantity
	inv, err := upsertInventoryTx(ctx, tx, productID, branchID, newQty, existingID)
	if err != nil {
		return nil, err
	}

	createdBy := nullableString(accountID)
	referenceID := nullableString(returnID)
	var referenceType interface{}
	if returnID != "" {
		referenceType = "return"
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO inventory_adjustments (product_id, branch_id, adjustment_type, quantity_change, quantity_before, quantity_after, reference_id, reference_type, created_by)
		VALUES ($1, $2, 'return', $3, $4, $5, $6, $7, $8)
	`, productID, branchID, quantity, currentQty, newQty, referenceID, referenceType, createdBy)
	if err != nil {
		return nil, fmt.Errorf("insert adjustment: %w", err)
	}

	return inv, nil
}

// ListInventory lists inventory with filters and pagination
func (s *Service) ListInventory(ctx context.Context, params InventoryListParams) (*InventoryListResponse, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	whereClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.BranchID != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("i.branch_id = $%d", argIdx))
		args = append(args, params.BranchID)
		argIdx++
	}
	if params.NegativeOnly {
		whereClauses = append(whereClauses, "i.quantity < 0")
	}
	if params.Search != "" {
		search := "%" + strings.ToLower(params.Search) + "%"
		whereClauses = append(whereClauses, fmt.Sprintf("(LOWER(p.sku) LIKE $%d OR LOWER(p.name) LIKE $%d)", argIdx, argIdx))
		args = append(args, search)
		argIdx++
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM inventory i
		JOIN products p ON p.id = i.product_id
		%s
	`, whereSQL)
	var total int
	err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("count inventory: %w", err)
	}

	offset := (params.Page - 1) * params.PageSize
	args = append(args, params.PageSize, offset)

	listQuery := fmt.Sprintf(`
		SELECT i.id, i.product_id, i.branch_id, i.quantity, i.created_at, i.updated_at,
			p.sku, p.name, p.barcode
		FROM inventory i
		JOIN products p ON p.id = i.product_id
		%s
		ORDER BY p.name ASC
		LIMIT $%d OFFSET $%d
	`, whereSQL, argIdx, argIdx+1)

	rows, err := s.db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list inventory: %w", err)
	}
	defer rows.Close()

	items := []InventoryWithProduct{}
	for rows.Next() {
		var inv Inventory
		var sku, name string
		var barcode *string
		if err := rows.Scan(&inv.ID, &inv.ProductID, &inv.BranchID, &inv.Quantity, &inv.CreatedAt, &inv.UpdatedAt, &sku, &name, &barcode); err != nil {
			return nil, fmt.Errorf("scan inventory: %w", err)
		}
		items = append(items, InventoryWithProduct{
			Inventory:   inv,
			ProductSKU:  sku,
			ProductName: name,
			Barcode:     barcode,
		})
	}

	return &InventoryListResponse{
		Items:    items,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// GetAdjustments lists adjustment history for a product at a branch
func (s *Service) GetAdjustments(ctx context.Context, productID, branchID string, page, pageSize int) (*AdjustmentListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var total int
	err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM inventory_adjustments
		WHERE product_id = $1 AND branch_id = $2
	`, productID, branchID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("count adjustments: %w", err)
	}

	offset := (page - 1) * pageSize
	rows, err := s.db.Query(ctx, `
		SELECT id, product_id, branch_id, adjustment_type, quantity_change, quantity_before, quantity_after,
			reason, reference_id, reference_type, created_by, created_at
		FROM inventory_adjustments
		WHERE product_id = $1 AND branch_id = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, productID, branchID, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("list adjustments: %w", err)
	}
	defer rows.Close()

	adjustments := []InventoryAdjustment{}
	for rows.Next() {
		var adj InventoryAdjustment
		if err := rows.Scan(&adj.ID, &adj.ProductID, &adj.BranchID, &adj.AdjustmentType, &adj.QuantityChange,
			&adj.QuantityBefore, &adj.QuantityAfter, &adj.Reason, &adj.ReferenceID, &adj.ReferenceType, &adj.CreatedBy, &adj.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan adjustment: %w", err)
		}
		adjustments = append(adjustments, adj)
	}

	return &AdjustmentListResponse{
		Adjustments: adjustments,
		Total:       total,
		Page:        page,
		PageSize:    pageSize,
	}, nil
}

// GetNegativeStock lists inventory items with negative quantity
func (s *Service) GetNegativeStock(ctx context.Context, branchID string, page, pageSize int) (*InventoryListResponse, error) {
	params := InventoryListParams{
		BranchID:     branchID,
		NegativeOnly: true,
		Page:         page,
		PageSize:     pageSize,
	}
	return s.ListInventory(ctx, params)
}
