package conflicts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrConflictNotFound = errors.New("conflict not found")
	ErrProductNotFound  = errors.New("product not found")
	ErrNotHQProduct     = errors.New("product is not HQ-owned")
	ErrNotLocalProduct  = errors.New("product is not local")
	ErrBranchMismatch   = errors.New("product does not belong to branch")
	ErrAlreadyResolved  = errors.New("conflict already resolved")
	ErrInvalidAction    = errors.New("invalid action")
)

// Service handles SKU conflict operations
type Service struct {
	db *pgxpool.Pool
}

// NewService creates a new conflicts service
func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

type productSnapshot struct {
	ID            string  `json:"id"`
	SKU           string  `json:"sku"`
	Barcode       *string `json:"barcode,omitempty"`
	Name          string  `json:"name"`
	Description   *string `json:"description,omitempty"`
	Category      *string `json:"category,omitempty"`
	Unit          string  `json:"unit"`
	BasePrice     float64 `json:"base_price"`
	CostPrice     float64 `json:"cost_price"`
	VATRate       float64 `json:"vat_rate"`
	VATIncluded   bool    `json:"vat_included"`
	OwnerType     string  `json:"owner_type"`
	OwnerBranchID *string `json:"owner_branch_id,omitempty"`
	IsActive      bool    `json:"is_active"`
	ImageURL      *string `json:"image_url,omitempty"`
}

func (s *Service) fetchProductSnapshot(ctx context.Context, productID string) (*productSnapshot, error) {
	var p productSnapshot
	err := s.db.QueryRow(ctx, `
        SELECT id, sku, barcode, name, description, category, unit, base_price, cost_price, vat_rate, vat_included,
               owner_type, owner_branch_id, is_active, image_url
        FROM products WHERE id = $1
    `, productID).Scan(
		&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.Category, &p.Unit, &p.BasePrice, &p.CostPrice,
		&p.VATRate, &p.VATIncluded, &p.OwnerType, &p.OwnerBranchID, &p.IsActive, &p.ImageURL,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("get product: %w", err)
	}
	return &p, nil
}

// CreateOverride creates a conflict for branch override on HQ product
func (s *Service) CreateOverride(ctx context.Context, branchID, accountID string, req CreateOverrideRequest) (*SKUConflict, error) {
	snapshot, err := s.fetchProductSnapshot(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}
	if snapshot.OwnerType != "hq" {
		return nil, ErrNotHQProduct
	}

	originalJSON, err := json.Marshal(snapshot)
	if err != nil {
		return nil, fmt.Errorf("marshal original data: %w", err)
	}
	overrideJSON, err := json.Marshal(req.OverrideData)
	if err != nil {
		return nil, fmt.Errorf("marshal override data: %w", err)
	}

	var conflict SKUConflict
	err = s.db.QueryRow(ctx, `
        INSERT INTO sku_conflicts (product_id, branch_id, conflict_type, override_data, original_data, status, created_by)
        VALUES ($1, $2, 'override', $3, $4, 'pending', $5)
        RETURNING id, product_id, branch_id, conflict_type, override_data, original_data, status,
                  resolved_by, resolved_at, resolution_note, created_by, created_at, updated_at
    `, req.ProductID, branchID, overrideJSON, originalJSON, accountID).Scan(
		&conflict.ID, &conflict.ProductID, &conflict.BranchID, &conflict.ConflictType, &conflict.OverrideData,
		&conflict.OriginalData, &conflict.Status, &conflict.ResolvedBy, &conflict.ResolvedAt, &conflict.ResolutionNote,
		&conflict.CreatedBy, &conflict.CreatedAt, &conflict.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create override conflict: %w", err)
	}
	return &conflict, nil
}

// SubmitLocalSKU creates a conflict for local SKU submission
func (s *Service) SubmitLocalSKU(ctx context.Context, branchID, accountID string, req SubmitLocalSKURequest) (*SKUConflict, error) {
	snapshot, err := s.fetchProductSnapshot(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}
	if snapshot.OwnerType != "local" {
		return nil, ErrNotLocalProduct
	}
	if snapshot.OwnerBranchID == nil || *snapshot.OwnerBranchID != branchID {
		return nil, ErrBranchMismatch
	}

	overrideJSON, err := json.Marshal(snapshot)
	if err != nil {
		return nil, fmt.Errorf("marshal override data: %w", err)
	}
	originalJSON := []byte(`{}`)

	var conflict SKUConflict
	err = s.db.QueryRow(ctx, `
        INSERT INTO sku_conflicts (product_id, branch_id, conflict_type, override_data, original_data, status, created_by)
        VALUES ($1, $2, 'new_local', $3, $4, 'pending', $5)
        RETURNING id, product_id, branch_id, conflict_type, override_data, original_data, status,
                  resolved_by, resolved_at, resolution_note, created_by, created_at, updated_at
    `, req.ProductID, branchID, overrideJSON, originalJSON, accountID).Scan(
		&conflict.ID, &conflict.ProductID, &conflict.BranchID, &conflict.ConflictType, &conflict.OverrideData,
		&conflict.OriginalData, &conflict.Status, &conflict.ResolvedBy, &conflict.ResolvedAt, &conflict.ResolutionNote,
		&conflict.CreatedBy, &conflict.CreatedAt, &conflict.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("submit local SKU conflict: %w", err)
	}
	return &conflict, nil
}

// ResolveConflict resolves a SKU conflict
func (s *Service) ResolveConflict(ctx context.Context, conflictID, accountID string, req ResolveConflictRequest) (*SKUConflict, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var conflict SKUConflict
	err = tx.QueryRow(ctx, `
        SELECT id, product_id, branch_id, conflict_type, override_data, original_data, status,
               resolved_by, resolved_at, resolution_note, created_by, created_at, updated_at
        FROM sku_conflicts WHERE id = $1 FOR UPDATE
    `, conflictID).Scan(
		&conflict.ID, &conflict.ProductID, &conflict.BranchID, &conflict.ConflictType, &conflict.OverrideData,
		&conflict.OriginalData, &conflict.Status, &conflict.ResolvedBy, &conflict.ResolvedAt, &conflict.ResolutionNote,
		&conflict.CreatedBy, &conflict.CreatedAt, &conflict.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConflictNotFound
		}
		return nil, fmt.Errorf("get conflict: %w", err)
	}
	if conflict.Status != "pending" {
		return nil, ErrAlreadyResolved
	}

	note := req.Note
	resolvedAt := time.Now()

	switch req.Action {
	case "approve":
		if conflict.ConflictType == "override" {
			if err := applyOverrideToProduct(ctx, tx, conflict.ProductID, conflict.OverrideData); err != nil {
				return nil, err
			}
		} else if conflict.ConflictType == "new_local" {
			_, err = tx.Exec(ctx, `
                UPDATE products SET owner_type = 'hq', owner_branch_id = NULL, updated_at = NOW()
                WHERE id = $1
            `, conflict.ProductID)
			if err != nil {
				return nil, fmt.Errorf("approve local SKU: %w", err)
			}
		}

		err = updateConflictStatus(ctx, tx, conflictID, "approved", accountID, &resolvedAt, &note)
		if err != nil {
			return nil, err
		}
	case "reject":
		err = updateConflictStatus(ctx, tx, conflictID, "rejected", accountID, &resolvedAt, &note)
		if err != nil {
			return nil, err
		}

		if err := insertConflictNotification(ctx, tx, conflict, "SKU conflict rejected", accountID); err != nil {
			return nil, err
		}
	case "force":
		err = updateConflictStatus(ctx, tx, conflictID, "force_overwritten", accountID, &resolvedAt, &note)
		if err != nil {
			return nil, err
		}

		if err := insertConflictNotification(ctx, tx, conflict, "SKU conflict force overwritten", accountID); err != nil {
			return nil, err
		}
	default:
		return nil, ErrInvalidAction
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return s.getConflict(ctx, conflictID)
}

func applyOverrideToProduct(ctx context.Context, tx pgx.Tx, productID string, overrideData json.RawMessage) error {
	var overrides map[string]interface{}
	if err := json.Unmarshal(overrideData, &overrides); err != nil {
		return fmt.Errorf("unmarshal override data: %w", err)
	}

	if len(overrides) == 0 {
		return nil
	}

	allowed := map[string]bool{
		"sku":          true,
		"barcode":      true,
		"name":         true,
		"description":  true,
		"category":     true,
		"unit":         true,
		"base_price":   true,
		"cost_price":   true,
		"vat_rate":     true,
		"vat_included": true,
		"is_active":    true,
		"image_url":    true,
	}

	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	for key, val := range overrides {
		if !allowed[key] {
			continue
		}
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", key, argIdx))
		args = append(args, val)
		argIdx++
	}

	if len(setClauses) == 0 {
		return nil
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, productID)

	query := fmt.Sprintf("UPDATE products SET %s WHERE id = $%d", strings.Join(setClauses, ", "), argIdx)
	_, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("apply override to product: %w", err)
	}
	return nil
}

func updateConflictStatus(ctx context.Context, tx pgx.Tx, conflictID, status, accountID string, resolvedAt *time.Time, note *string) error {
	_, err := tx.Exec(ctx, `
        UPDATE sku_conflicts
        SET status = $1, resolved_by = $2, resolved_at = $3, resolution_note = $4, updated_at = NOW()
        WHERE id = $5
    `, status, accountID, resolvedAt, note, conflictID)
	if err != nil {
		return fmt.Errorf("update conflict status: %w", err)
	}
	return nil
}

func insertConflictNotification(ctx context.Context, tx pgx.Tx, conflict SKUConflict, title, accountID string) error {
	var productName string
	err := tx.QueryRow(ctx, `SELECT name FROM products WHERE id = $1`, conflict.ProductID).Scan(&productName)
	if err != nil {
		return fmt.Errorf("fetch product name: %w", err)
	}
	message := fmt.Sprintf("Conflict for product %s was %s", productName, conflict.Status)

	_, err = tx.Exec(ctx, `
        INSERT INTO notifications (account_id, branch_id, type, title, message, reference_id, reference_type)
        VALUES ($1, $2, 'sku_conflict', $3, $4, $5, 'sku_conflict')
    `, accountID, conflict.BranchID, title, message, conflict.ID)
	if err != nil {
		return fmt.Errorf("insert notification: %w", err)
	}
	return nil
}

func (s *Service) getConflict(ctx context.Context, conflictID string) (*SKUConflict, error) {
	var c SKUConflict
	err := s.db.QueryRow(ctx, `
        SELECT id, product_id, branch_id, conflict_type, override_data, original_data, status,
               resolved_by, resolved_at, resolution_note, created_by, created_at, updated_at
        FROM sku_conflicts WHERE id = $1
    `, conflictID).Scan(
		&c.ID, &c.ProductID, &c.BranchID, &c.ConflictType, &c.OverrideData, &c.OriginalData, &c.Status,
		&c.ResolvedBy, &c.ResolvedAt, &c.ResolutionNote, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConflictNotFound
		}
		return nil, fmt.Errorf("get conflict: %w", err)
	}
	return &c, nil
}

// GetConflict returns a conflict with product and branch info
func (s *Service) GetConflict(ctx context.Context, conflictID string) (*SKUConflictWithProduct, error) {
	var c SKUConflictWithProduct
	err := s.db.QueryRow(ctx, `
        SELECT c.id, c.product_id, c.branch_id, c.conflict_type, c.override_data, c.original_data, c.status,
               c.resolved_by, c.resolved_at, c.resolution_note, c.created_by, c.created_at, c.updated_at,
               p.sku, p.name, b.name
        FROM sku_conflicts c
        JOIN products p ON p.id = c.product_id
        JOIN branches b ON b.id = c.branch_id
        WHERE c.id = $1
    `, conflictID).Scan(
		&c.ID, &c.ProductID, &c.BranchID, &c.ConflictType, &c.OverrideData, &c.OriginalData, &c.Status,
		&c.ResolvedBy, &c.ResolvedAt, &c.ResolutionNote, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
		&c.ProductSKU, &c.ProductName, &c.BranchName,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConflictNotFound
		}
		return nil, fmt.Errorf("get conflict: %w", err)
	}
	return &c, nil
}

// ListConflicts lists conflicts with filters and pagination
func (s *Service) ListConflicts(ctx context.Context, params ConflictListParams) (*ConflictListResponse, error) {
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
		whereClauses = append(whereClauses, fmt.Sprintf("c.branch_id = $%d", argIdx))
		args = append(args, params.BranchID)
		argIdx++
	}
	if params.Status != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("c.status = $%d", argIdx))
		args = append(args, params.Status)
		argIdx++
	}
	if params.ConflictType != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("c.conflict_type = $%d", argIdx))
		args = append(args, params.ConflictType)
		argIdx++
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countQuery := fmt.Sprintf(`
        SELECT COUNT(*) FROM sku_conflicts c
        %s
    `, whereSQL)
	var total int
	err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("count conflicts: %w", err)
	}

	offset := (params.Page - 1) * params.PageSize
	args = append(args, params.PageSize, offset)

	listQuery := fmt.Sprintf(`
        SELECT c.id, c.product_id, c.branch_id, c.conflict_type, c.override_data, c.original_data, c.status,
               c.resolved_by, c.resolved_at, c.resolution_note, c.created_by, c.created_at, c.updated_at,
               p.sku, p.name, b.name
        FROM sku_conflicts c
        JOIN products p ON p.id = c.product_id
        JOIN branches b ON b.id = c.branch_id
        %s
        ORDER BY c.created_at DESC
        LIMIT $%d OFFSET $%d
    `, whereSQL, argIdx, argIdx+1)

	rows, err := s.db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list conflicts: %w", err)
	}
	defer rows.Close()

	conflicts := []SKUConflictWithProduct{}
	for rows.Next() {
		var c SKUConflictWithProduct
		if err := rows.Scan(
			&c.ID, &c.ProductID, &c.BranchID, &c.ConflictType, &c.OverrideData, &c.OriginalData, &c.Status,
			&c.ResolvedBy, &c.ResolvedAt, &c.ResolutionNote, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
			&c.ProductSKU, &c.ProductName, &c.BranchName,
		); err != nil {
			return nil, fmt.Errorf("scan conflict: %w", err)
		}
		conflicts = append(conflicts, c)
	}

	return &ConflictListResponse{
		Conflicts: conflicts,
		Total:     total,
		Page:      params.Page,
		PageSize:  params.PageSize,
	}, nil
}

// ListPendingConflicts lists pending conflicts across all branches
func (s *Service) ListPendingConflicts(ctx context.Context, page, pageSize int) (*ConflictListResponse, error) {
	params := ConflictListParams{
		Status:   "pending",
		Page:     page,
		PageSize: pageSize,
	}
	return s.ListConflicts(ctx, params)
}
