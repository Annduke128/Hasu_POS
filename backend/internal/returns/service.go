package returns

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/annduke/hasu-pos/backend/internal/inventory"
	"github.com/annduke/hasu-pos/backend/internal/promotions"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Service handles return business logic
type Service struct {
	db            *pgxpool.Pool
	inventorySvc  *inventory.Service
	promotionsSvc *promotions.Service
}

// NewService creates a new returns service
func NewService(db *pgxpool.Pool, invSvc *inventory.Service, promoSvc *promotions.Service) *Service {
	return &Service{
		db:            db,
		inventorySvc:  invSvc,
		promotionsSvc: promoSvc,
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// orderItemRow is the info we need from order_items
type orderItemRow struct {
	ID             string
	ProductID      string
	ProductName    string
	ProductSKU     string
	Quantity       float64
	UnitPrice      float64
	DiscountAmount float64
	VATRate        float64
	VATIncluded    bool
	VATAmount      float64
	LineTotal      float64
	PromotionID    *string
	PromotionName  *string
}

// CreateReturn creates a return within a transaction:
// 1. Validate order exists & belongs to branch
// 2. Validate items belong to order and qty is valid
// 3. Recalculate promo if partial return
// 4. Generate return number (RT-BRANCH-YYYYMMDD-XXXX)
// 5. Insert return + items
// 6. Increment stock for each returned item
// 7. Update order status (returned / partially_returned)
func (s *Service) CreateReturn(ctx context.Context, branchID, accountID string, req CreateReturnRequest) (*ReturnWithItems, error) {
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("return must have at least 1 item")
	}
	validMethods := map[string]bool{"cash": true, "transfer": true, "card": true}
	if !validMethods[req.RefundMethod] {
		return nil, fmt.Errorf("invalid refund_method: must be cash, transfer, or card")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Validate order
	var orderStatus string
	var orderBranchID string
	var orderSubtotal, orderDiscount, orderVAT, orderTotal float64
	err = tx.QueryRow(ctx, `
		SELECT branch_id, status, subtotal, discount_amount, vat_amount, total_amount
		FROM orders WHERE id = $1 FOR UPDATE
	`, req.OrderID).Scan(&orderBranchID, &orderStatus, &orderSubtotal, &orderDiscount, &orderVAT, &orderTotal)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}
	if orderBranchID != branchID {
		return nil, fmt.Errorf("order does not belong to this branch")
	}
	if orderStatus == "returned" {
		return nil, fmt.Errorf("order already fully returned")
	}

	// 2. Fetch all order items
	rows, err := tx.Query(ctx, `
		SELECT id, product_id, product_name, product_sku,
			quantity, unit_price, discount_amount,
			vat_rate, vat_included, vat_amount, line_total,
			promotion_id, promotion_name
		FROM order_items WHERE order_id = $1
	`, req.OrderID)
	if err != nil {
		return nil, fmt.Errorf("fetch order items: %w", err)
	}
	defer rows.Close()

	orderItemsMap := make(map[string]orderItemRow)
	for rows.Next() {
		var oi orderItemRow
		if err := rows.Scan(
			&oi.ID, &oi.ProductID, &oi.ProductName, &oi.ProductSKU,
			&oi.Quantity, &oi.UnitPrice, &oi.DiscountAmount,
			&oi.VATRate, &oi.VATIncluded, &oi.VATAmount, &oi.LineTotal,
			&oi.PromotionID, &oi.PromotionName,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		orderItemsMap[oi.ID] = oi
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	// Fetch already returned quantities for this order
	alreadyReturned := make(map[string]float64) // order_item_id -> qty
	retRows, err := tx.Query(ctx, `
		SELECT ri.order_item_id, SUM(ri.quantity)
		FROM return_items ri
		JOIN returns r ON r.id = ri.return_id
		WHERE r.order_id = $1
		GROUP BY ri.order_item_id
	`, req.OrderID)
	if err != nil {
		return nil, fmt.Errorf("fetch already returned: %w", err)
	}
	defer retRows.Close()
	for retRows.Next() {
		var oiID string
		var qty float64
		if err := retRows.Scan(&oiID, &qty); err != nil {
			return nil, fmt.Errorf("scan returned: %w", err)
		}
		alreadyReturned[oiID] = qty
	}

	// Validate return items
	for _, ri := range req.Items {
		oi, ok := orderItemsMap[ri.OrderItemID]
		if !ok {
			return nil, fmt.Errorf("order_item %s not found in order", ri.OrderItemID)
		}
		if ri.Quantity <= 0 {
			return nil, fmt.Errorf("return quantity must be > 0 for item %s", ri.OrderItemID)
		}
		maxReturnable := oi.Quantity - alreadyReturned[ri.OrderItemID]
		if ri.Quantity > maxReturnable {
			return nil, fmt.Errorf("return quantity %.2f exceeds returnable %.2f for item %s",
				ri.Quantity, maxReturnable, ri.OrderItemID)
		}
	}

	// 3. Determine if full or partial return
	// Build remaining quantities after this return
	remainingQty := make(map[string]float64)
	for oiID, oi := range orderItemsMap {
		remainingQty[oiID] = oi.Quantity - alreadyReturned[oiID]
	}
	for _, ri := range req.Items {
		remainingQty[ri.OrderItemID] -= ri.Quantity
	}

	isFullReturn := true
	for _, qty := range remainingQty {
		if qty > 0 {
			isFullReturn = false
			break
		}
	}

	// 4. Calculate refund amounts per item
	// For partial returns: recalculate promos on remaining items to find discount adjustment
	var subtotal, discountAdj, vatAdj float64
	returnItems := make([]ReturnItem, len(req.Items))

	// Simple proportional refund per item: (returnQty / orderQty) * lineTotal
	for i, ri := range req.Items {
		oi := orderItemsMap[ri.OrderItemID]
		proportion := ri.Quantity / oi.Quantity
		lineRefund := round2(oi.LineTotal * proportion)
		lineSubtotal := round2(oi.UnitPrice * ri.Quantity)
		lineDiscountPortion := round2(oi.DiscountAmount * proportion)
		lineVATPortion := round2(oi.VATAmount * proportion)

		subtotal += lineSubtotal
		discountAdj += lineDiscountPortion
		vatAdj += lineVATPortion

		returnItems[i] = ReturnItem{
			OrderItemID:  ri.OrderItemID,
			ProductID:    oi.ProductID,
			Quantity:     ri.Quantity,
			UnitPrice:    oi.UnitPrice,
			RefundAmount: lineRefund,
		}
	}

	subtotal = round2(subtotal)
	discountAdj = round2(discountAdj)
	vatAdj = round2(vatAdj)

	// If partial return, recalculate promos on remaining items to see if promo conditions still met
	if !isFullReturn {
		var remainingCartItems []promotions.CartItem
		var remainingOrderTotal float64
		for oiID, qty := range remainingQty {
			if qty > 0 {
				oi := orderItemsMap[oiID]
				lt := round2(oi.UnitPrice * qty)
				remainingOrderTotal += lt
				remainingCartItems = append(remainingCartItems, promotions.CartItem{
					ProductID: oi.ProductID,
					Quantity:  int(qty),
					UnitPrice: oi.UnitPrice,
					LineTotal: lt,
				})
			}
		}

		if len(remainingCartItems) > 0 {
			newPromo, err := s.promotionsSvc.CalculatePromotions(ctx, promotions.CalculatePromosRequest{
				BranchID:   branchID,
				Items:      remainingCartItems,
				OrderTotal: round2(remainingOrderTotal),
			})
			if err != nil {
				// Non-fatal: use proportional fallback
				_ = newPromo
			} else {
				// Compare old total discount vs new remaining discount
				// If promo conditions violated, the new discount will be less
				oldTotalDiscount := orderDiscount
				newTotalDiscount := newPromo.TotalDiscount
				// The extra discount to refund = old discount - new discount - already refunded discounts
				var alreadyRefundedDiscount float64
				err = tx.QueryRow(ctx, `
					SELECT COALESCE(SUM(discount_adjustment), 0)
					FROM returns WHERE order_id = $1
				`, req.OrderID).Scan(&alreadyRefundedDiscount)
				if err != nil {
					return nil, fmt.Errorf("fetch prior discount adjustments: %w", err)
				}
				// Discount adjustment for this return = proportional + any extra from promo condition violation
				promoLoss := round2(oldTotalDiscount - newTotalDiscount - alreadyRefundedDiscount)
				if promoLoss > discountAdj {
					discountAdj = promoLoss
				}
			}
		}
	}

	refundAmount := round2(subtotal - discountAdj + vatAdj)
	// For VAT-included items, refund = lineTotal sum directly
	var totalLineRefund float64
	for _, ri := range returnItems {
		totalLineRefund += ri.RefundAmount
	}
	refundAmount = round2(totalLineRefund)

	// 5. Generate return number
	returnNumber, err := s.generateReturnNumber(ctx, tx, branchID)
	if err != nil {
		return nil, fmt.Errorf("generate return number: %w", err)
	}

	isSynced := true
	if req.IsSynced != nil {
		isSynced = *req.IsSynced
	}

	// 6. Insert return
	var ret Return
	err = tx.QueryRow(ctx, `
		INSERT INTO returns (
			return_number, order_id, branch_id, created_by,
			subtotal, discount_adjustment, vat_adjustment, refund_amount,
			refund_method, reason, is_synced, synced_at, client_id
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, return_number, order_id, branch_id, created_by,
			subtotal, discount_adjustment, vat_adjustment, refund_amount,
			refund_method, reason, is_synced, synced_at, client_id,
			created_at, updated_at
	`,
		returnNumber, req.OrderID, branchID, accountID,
		subtotal, discountAdj, vatAdj, refundAmount,
		req.RefundMethod, req.Reason, isSynced,
		func() *time.Time {
			if isSynced {
				t := time.Now().UTC()
				return &t
			}
			return nil
		}(),
		req.ClientID,
	).Scan(
		&ret.ID, &ret.ReturnNumber, &ret.OrderID, &ret.BranchID, &ret.CreatedBy,
		&ret.Subtotal, &ret.DiscountAdjustment, &ret.VATAdjustment, &ret.RefundAmount,
		&ret.RefundMethod, &ret.Reason, &ret.IsSynced, &ret.SyncedAt, &ret.ClientID,
		&ret.CreatedAt, &ret.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert return: %w", err)
	}

	// Insert return items
	for i := range returnItems {
		ri := &returnItems[i]
		err = tx.QueryRow(ctx, `
			INSERT INTO return_items (return_id, order_item_id, product_id, quantity, unit_price, refund_amount)
			VALUES ($1,$2,$3,$4,$5,$6)
			RETURNING id, created_at
		`, ret.ID, ri.OrderItemID, ri.ProductID, ri.Quantity, ri.UnitPrice, ri.RefundAmount,
		).Scan(&ri.ID, &ri.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("insert return_item: %w", err)
		}
		ri.ReturnID = ret.ID
	}

	// 7. Increment stock for each returned item
	for _, ri := range returnItems {
		_, err := s.inventorySvc.IncrementStockTx(ctx, tx, ri.ProductID, branchID, ri.Quantity, ret.ID, accountID)
		if err != nil {
			return nil, fmt.Errorf("increment stock for %s: %w", ri.ProductID, err)
		}
	}

	// 8. Update order status
	newStatus := "partially_returned"
	if isFullReturn {
		newStatus = "returned"
	}
	_, err = tx.Exec(ctx, `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`, newStatus, req.OrderID)
	if err != nil {
		return nil, fmt.Errorf("update order status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return &ReturnWithItems{
		Return: ret,
		Items:  returnItems,
	}, nil
}

// generateReturnNumber generates RT-BRANCHCODE-YYYYMMDD-XXXX
func (s *Service) generateReturnNumber(ctx context.Context, tx pgx.Tx, branchID string) (string, error) {
	var branchCode, tz string
	err := tx.QueryRow(ctx,
		`SELECT code, timezone FROM branches WHERE id = $1`, branchID,
	).Scan(&branchCode, &tz)
	if err != nil {
		return "", fmt.Errorf("get branch: %w", err)
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("ICT", 7*3600)
	}
	today := time.Now().In(loc)
	dateStr := today.Format("20060102")

	var nextNum int
	err = tx.QueryRow(ctx, `
		INSERT INTO return_counters (branch_id, return_date, last_number)
		VALUES ($1, $2, 1)
		ON CONFLICT (branch_id, return_date)
		DO UPDATE SET last_number = return_counters.last_number + 1
		RETURNING last_number
	`, branchID, today.Format("2006-01-02")).Scan(&nextNum)
	if err != nil {
		return "", fmt.Errorf("increment return counter: %w", err)
	}

	return fmt.Sprintf("RT-%s-%s-%04d", strings.ToUpper(branchCode), dateStr, nextNum), nil
}

// GetReturn fetches a return with its items
func (s *Service) GetReturn(ctx context.Context, returnID, branchID string) (*ReturnWithItems, error) {
	var ret Return
	err := s.db.QueryRow(ctx, `
		SELECT id, return_number, order_id, branch_id, created_by,
			subtotal, discount_adjustment, vat_adjustment, refund_amount,
			refund_method, reason, is_synced, synced_at, client_id,
			created_at, updated_at
		FROM returns
		WHERE id = $1 AND branch_id = $2
	`, returnID, branchID).Scan(
		&ret.ID, &ret.ReturnNumber, &ret.OrderID, &ret.BranchID, &ret.CreatedBy,
		&ret.Subtotal, &ret.DiscountAdjustment, &ret.VATAdjustment, &ret.RefundAmount,
		&ret.RefundMethod, &ret.Reason, &ret.IsSynced, &ret.SyncedAt, &ret.ClientID,
		&ret.CreatedAt, &ret.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get return: %w", err)
	}

	items, err := s.getReturnItems(ctx, returnID)
	if err != nil {
		return nil, err
	}

	return &ReturnWithItems{Return: ret, Items: items}, nil
}

// getReturnItems fetches items for a return
func (s *Service) getReturnItems(ctx context.Context, returnID string) ([]ReturnItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, return_id, order_item_id, product_id, quantity, unit_price, refund_amount, created_at
		FROM return_items
		WHERE return_id = $1
		ORDER BY created_at
	`, returnID)
	if err != nil {
		return nil, fmt.Errorf("query return items: %w", err)
	}
	defer rows.Close()

	var items []ReturnItem
	for rows.Next() {
		var ri ReturnItem
		if err := rows.Scan(&ri.ID, &ri.ReturnID, &ri.OrderItemID, &ri.ProductID, &ri.Quantity, &ri.UnitPrice, &ri.RefundAmount, &ri.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan return item: %w", err)
		}
		items = append(items, ri)
	}
	return items, rows.Err()
}

// ListReturns returns a paginated list of returns for a branch
func (s *Service) ListReturns(ctx context.Context, params ReturnListParams) (*ReturnListResponse, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	where := []string{"branch_id = $1"}
	args := []interface{}{params.BranchID}
	argIdx := 2

	if params.OrderID != "" {
		where = append(where, fmt.Sprintf("order_id = $%d", argIdx))
		args = append(args, params.OrderID)
		argIdx++
	}
	if params.DateFrom != "" {
		where = append(where, fmt.Sprintf("created_at >= $%d", argIdx))
		args = append(args, params.DateFrom)
		argIdx++
	}
	if params.DateTo != "" {
		where = append(where, fmt.Sprintf("created_at < ($%d::date + interval '1 day')", argIdx))
		args = append(args, params.DateTo)
		argIdx++
	}
	if params.Search != "" {
		where = append(where, fmt.Sprintf("return_number ILIKE $%d", argIdx))
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")

	var total int
	countQ := fmt.Sprintf("SELECT COUNT(*) FROM returns WHERE %s", whereClause)
	if err := s.db.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count returns: %w", err)
	}

	offset := (params.Page - 1) * params.PageSize
	listQ := fmt.Sprintf(`
		SELECT id, return_number, order_id, branch_id, created_by,
			subtotal, discount_adjustment, vat_adjustment, refund_amount,
			refund_method, reason, is_synced, synced_at, client_id,
			created_at, updated_at
		FROM returns
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)
	args = append(args, params.PageSize, offset)

	rows, err := s.db.Query(ctx, listQ, args...)
	if err != nil {
		return nil, fmt.Errorf("list returns: %w", err)
	}
	defer rows.Close()

	var rets []Return
	for rows.Next() {
		var r Return
		if err := rows.Scan(
			&r.ID, &r.ReturnNumber, &r.OrderID, &r.BranchID, &r.CreatedBy,
			&r.Subtotal, &r.DiscountAdjustment, &r.VATAdjustment, &r.RefundAmount,
			&r.RefundMethod, &r.Reason, &r.IsSynced, &r.SyncedAt, &r.ClientID,
			&r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan return: %w", err)
		}
		rets = append(rets, r)
	}

	return &ReturnListResponse{
		Returns:  rets,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}
