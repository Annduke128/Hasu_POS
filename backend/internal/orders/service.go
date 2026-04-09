package orders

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

// Service handles order business logic
type Service struct {
	db            *pgxpool.Pool
	inventorySvc  *inventory.Service
	promotionsSvc *promotions.Service
}

// NewService creates a new orders service
func NewService(db *pgxpool.Pool, invSvc *inventory.Service, promoSvc *promotions.Service) *Service {
	return &Service{
		db:            db,
		inventorySvc:  invSvc,
		promotionsSvc: promoSvc,
	}
}

// round2 rounds to 2 decimal places
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// CreateOrder creates a new order within a transaction:
// 1. Validate items exist & fetch product info
// 2. Calculate promotions
// 3. Generate order number (BRANCH-YYYYMMDD-XXXX)
// 4. Insert order + items
// 5. Decrement stock for each item
func (s *Service) CreateOrder(ctx context.Context, branchID, accountID string, req CreateOrderRequest) (*CreateOrderResponse, error) {
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("order must have at least 1 item")
	}
	validMethods := map[string]bool{"cash": true, "transfer": true, "card": true}
	if !validMethods[req.PaymentMethod] {
		return nil, fmt.Errorf("invalid payment_method: must be cash, transfer, or card")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Fetch product info for all items
	type productInfo struct {
		ID          string
		Name        string
		SKU         string
		BasePrice   float64
		VATRate     float64
		VATIncluded bool
	}
	productIDs := make([]string, len(req.Items))
	for i, item := range req.Items {
		productIDs[i] = item.ProductID
	}

	products := make(map[string]productInfo)
	rows, err := tx.Query(ctx, `
		SELECT p.id, p.name, p.sku, 
			COALESCE(bp.price, p.base_price) AS price,
			p.vat_rate, p.vat_included
		FROM products p
		LEFT JOIN branch_prices bp ON bp.product_id = p.id AND bp.branch_id = $1
		WHERE p.id = ANY($2) AND p.is_active = TRUE
	`, branchID, productIDs)
	if err != nil {
		return nil, fmt.Errorf("fetch products: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pi productInfo
		if err := rows.Scan(&pi.ID, &pi.Name, &pi.SKU, &pi.BasePrice, &pi.VATRate, &pi.VATIncluded); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products[pi.ID] = pi
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	// Validate all products found
	for _, item := range req.Items {
		if _, ok := products[item.ProductID]; !ok {
			return nil, fmt.Errorf("product %s not found or inactive", item.ProductID)
		}
		if item.Quantity <= 0 {
			return nil, fmt.Errorf("quantity must be > 0 for product %s", item.ProductID)
		}
	}

	// 2. Calculate promotions
	cartItems := make([]promotions.CartItem, len(req.Items))
	var orderTotal float64
	for i, item := range req.Items {
		pi := products[item.ProductID]
		lineTotal := round2(pi.BasePrice * item.Quantity)
		orderTotal += lineTotal
		cartItems[i] = promotions.CartItem{
			ProductID: item.ProductID,
			Quantity:  int(item.Quantity),
			UnitPrice: pi.BasePrice,
			LineTotal: lineTotal,
		}
	}

	promoResult, err := s.promotionsSvc.CalculatePromotions(ctx, promotions.CalculatePromosRequest{
		BranchID:   branchID,
		Items:      cartItems,
		OrderTotal: round2(orderTotal),
	})
	if err != nil {
		return nil, fmt.Errorf("calculate promotions: %w", err)
	}

	// 3. Generate order number
	orderNumber, err := s.generateOrderNumber(ctx, tx, branchID)
	if err != nil {
		return nil, fmt.Errorf("generate order number: %w", err)
	}

	// 4. Build order items with calculated amounts
	var (
		subtotal      float64
		totalDiscount float64
		totalVAT      float64
	)
	orderItems := make([]OrderItem, len(req.Items))

	for i, item := range req.Items {
		pi := products[item.ProductID]
		lineSubtotal := round2(pi.BasePrice * item.Quantity)

		// Check if this product has a promo discount
		var itemDiscount float64
		var promoID *string
		var promoName *string
		if pd, ok := promoResult.ItemDiscounts[item.ProductID]; ok {
			itemDiscount = round2(pd.DiscountAmount)
			pid := pd.PromotionID
			pname := pd.Name
			promoID = &pid
			promoName = &pname
		}

		// VAT calculation on discounted amount
		afterDiscount := lineSubtotal - itemDiscount
		var vatAmount float64
		if pi.VATIncluded {
			// Price includes VAT, extract it
			vatAmount = round2(afterDiscount - afterDiscount/(1+pi.VATRate/100))
		} else {
			// Price excludes VAT, add it
			vatAmount = round2(afterDiscount * pi.VATRate / 100)
		}

		var lineTotal float64
		if pi.VATIncluded {
			lineTotal = round2(afterDiscount)
		} else {
			lineTotal = round2(afterDiscount + vatAmount)
		}

		subtotal += lineSubtotal
		totalDiscount += itemDiscount
		totalVAT += vatAmount

		orderItems[i] = OrderItem{
			ProductID:      item.ProductID,
			ProductName:    pi.Name,
			ProductSKU:     pi.SKU,
			Quantity:       item.Quantity,
			UnitPrice:      pi.BasePrice,
			DiscountAmount: itemDiscount,
			VATRate:        pi.VATRate,
			VATIncluded:    pi.VATIncluded,
			VATAmount:      vatAmount,
			LineTotal:      lineTotal,
			PromotionID:    promoID,
			PromotionName:  promoName,
		}
	}

	// Add order-level discount if any
	if promoResult.OrderDiscount != nil {
		totalDiscount += round2(promoResult.OrderDiscount.DiscountAmount)
	}

	subtotal = round2(subtotal)
	totalDiscount = round2(totalDiscount)
	totalVAT = round2(totalVAT)
	totalAmount := round2(subtotal - totalDiscount + totalVAT)
	// If VAT included, total = subtotal - discount (VAT already in subtotal)
	// Recalculate: sum of line totals minus order-level discount
	var sumLineTotals float64
	for _, oi := range orderItems {
		sumLineTotals += oi.LineTotal
	}
	if promoResult.OrderDiscount != nil {
		totalAmount = round2(sumLineTotals - promoResult.OrderDiscount.DiscountAmount)
	} else {
		totalAmount = round2(sumLineTotals)
	}

	changeAmount := round2(req.PaymentAmount - totalAmount)
	if changeAmount < 0 {
		changeAmount = 0
	}

	isSynced := true
	if req.IsSynced != nil {
		isSynced = *req.IsSynced
	}

	// Insert order
	var order Order
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (
			order_number, branch_id, created_by,
			subtotal, discount_amount, vat_amount, total_amount,
			payment_method, payment_amount, change_amount,
			status, is_synced, synced_at, client_id, notes
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING id, order_number, branch_id, created_by,
			subtotal, discount_amount, vat_amount, total_amount,
			payment_method, payment_amount, change_amount,
			status, is_synced, synced_at, client_id, notes,
			created_at, updated_at
	`,
		orderNumber, branchID, accountID,
		subtotal, totalDiscount, totalVAT, totalAmount,
		req.PaymentMethod, req.PaymentAmount, changeAmount,
		"completed", isSynced,
		func() *time.Time {
			if isSynced {
				t := time.Now().UTC()
				return &t
			}
			return nil
		}(),
		req.ClientID, req.Notes,
	).Scan(
		&order.ID, &order.OrderNumber, &order.BranchID, &order.CreatedBy,
		&order.Subtotal, &order.DiscountAmount, &order.VATAmount, &order.TotalAmount,
		&order.PaymentMethod, &order.PaymentAmount, &order.ChangeAmount,
		&order.Status, &order.IsSynced, &order.SyncedAt, &order.ClientID, &order.Notes,
		&order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert order: %w", err)
	}

	// Insert order items
	for i := range orderItems {
		oi := &orderItems[i]
		err = tx.QueryRow(ctx, `
			INSERT INTO order_items (
				order_id, product_id, product_name, product_sku,
				quantity, unit_price, discount_amount,
				vat_rate, vat_included, vat_amount, line_total,
				promotion_id, promotion_name
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
			RETURNING id, created_at
		`,
			order.ID, oi.ProductID, oi.ProductName, oi.ProductSKU,
			oi.Quantity, oi.UnitPrice, oi.DiscountAmount,
			oi.VATRate, oi.VATIncluded, oi.VATAmount, oi.LineTotal,
			oi.PromotionID, oi.PromotionName,
		).Scan(&oi.ID, &oi.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("insert order_item: %w", err)
		}
		oi.OrderID = order.ID
	}

	// 5. Decrement stock for each item
	var stockWarnings []StockWarning
	for _, item := range req.Items {
		pi := products[item.ProductID]
		inv, wentNegative, err := s.inventorySvc.DecrementStockTx(ctx, tx, item.ProductID, branchID, item.Quantity, order.ID, accountID)
		if err != nil {
			return nil, fmt.Errorf("decrement stock for %s: %w", item.ProductID, err)
		}
		if wentNegative {
			if !item.AllowNegativeStock {
				return nil, fmt.Errorf("insufficient stock for %s (%s): current=%v, requested=%v",
					pi.Name, pi.SKU, inv.Quantity+item.Quantity, item.Quantity)
			}
			stockWarnings = append(stockWarnings, StockWarning{
				ProductID:    item.ProductID,
				ProductName:  pi.Name,
				CurrentQty:   inv.Quantity + item.Quantity,
				RequestedQty: item.Quantity,
				ResultingQty: inv.Quantity,
			})
		}
		_ = inv
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return &CreateOrderResponse{
		Order: &OrderWithItems{
			Order: order,
			Items: orderItems,
		},
		StockWarnings: stockWarnings,
	}, nil
}

// generateOrderNumber generates BRANCHCODE-YYYYMMDD-XXXX within a transaction
func (s *Service) generateOrderNumber(ctx context.Context, tx pgx.Tx, branchID string) (string, error) {
	// Get branch code and timezone
	var branchCode, tz string
	err := tx.QueryRow(ctx,
		`SELECT code, timezone FROM branches WHERE id = $1`, branchID,
	).Scan(&branchCode, &tz)
	if err != nil {
		return "", fmt.Errorf("get branch: %w", err)
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("ICT", 7*3600) // fallback to UTC+7
	}
	today := time.Now().In(loc)
	dateStr := today.Format("20060102")

	// Upsert counter with row lock
	var nextNum int
	err = tx.QueryRow(ctx, `
		INSERT INTO order_counters (branch_id, order_date, last_number)
		VALUES ($1, $2, 1)
		ON CONFLICT (branch_id, order_date)
		DO UPDATE SET last_number = order_counters.last_number + 1
		RETURNING last_number
	`, branchID, today.Format("2006-01-02")).Scan(&nextNum)
	if err != nil {
		return "", fmt.Errorf("increment counter: %w", err)
	}

	return fmt.Sprintf("%s-%s-%04d", strings.ToUpper(branchCode), dateStr, nextNum), nil
}

// GetOrder fetches an order with its items
func (s *Service) GetOrder(ctx context.Context, orderID, branchID string) (*OrderWithItems, error) {
	var o Order
	err := s.db.QueryRow(ctx, `
		SELECT id, order_number, branch_id, created_by,
			subtotal, discount_amount, vat_amount, total_amount,
			payment_method, payment_amount, change_amount,
			status, is_synced, synced_at, client_id, notes,
			created_at, updated_at
		FROM orders
		WHERE id = $1 AND branch_id = $2
	`, orderID, branchID).Scan(
		&o.ID, &o.OrderNumber, &o.BranchID, &o.CreatedBy,
		&o.Subtotal, &o.DiscountAmount, &o.VATAmount, &o.TotalAmount,
		&o.PaymentMethod, &o.PaymentAmount, &o.ChangeAmount,
		&o.Status, &o.IsSynced, &o.SyncedAt, &o.ClientID, &o.Notes,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get order: %w", err)
	}

	items, err := s.getOrderItems(ctx, orderID)
	if err != nil {
		return nil, err
	}

	return &OrderWithItems{Order: o, Items: items}, nil
}

// getOrderItems fetches items for an order
func (s *Service) getOrderItems(ctx context.Context, orderID string) ([]OrderItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, order_id, product_id, product_name, product_sku,
			quantity, unit_price, discount_amount,
			vat_rate, vat_included, vat_amount, line_total,
			promotion_id, promotion_name, created_at
		FROM order_items
		WHERE order_id = $1
		ORDER BY created_at
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	var items []OrderItem
	for rows.Next() {
		var oi OrderItem
		if err := rows.Scan(
			&oi.ID, &oi.OrderID, &oi.ProductID, &oi.ProductName, &oi.ProductSKU,
			&oi.Quantity, &oi.UnitPrice, &oi.DiscountAmount,
			&oi.VATRate, &oi.VATIncluded, &oi.VATAmount, &oi.LineTotal,
			&oi.PromotionID, &oi.PromotionName, &oi.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		items = append(items, oi)
	}
	return items, rows.Err()
}

// ListOrders returns a paginated list of orders for a branch
func (s *Service) ListOrders(ctx context.Context, params OrderListParams) (*OrderListResponse, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	where := []string{"branch_id = $1"}
	args := []interface{}{params.BranchID}
	argIdx := 2

	if params.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, params.Status)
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
		where = append(where, fmt.Sprintf("order_number ILIKE $%d", argIdx))
		args = append(args, "%"+params.Search+"%")
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")

	// Count
	var total int
	countQ := fmt.Sprintf("SELECT COUNT(*) FROM orders WHERE %s", whereClause)
	if err := s.db.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count orders: %w", err)
	}

	// Fetch
	offset := (params.Page - 1) * params.PageSize
	listQ := fmt.Sprintf(`
		SELECT id, order_number, branch_id, created_by,
			subtotal, discount_amount, vat_amount, total_amount,
			payment_method, payment_amount, change_amount,
			status, is_synced, synced_at, client_id, notes,
			created_at, updated_at
		FROM orders
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)
	args = append(args, params.PageSize, offset)

	rows, err := s.db.Query(ctx, listQ, args...)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(
			&o.ID, &o.OrderNumber, &o.BranchID, &o.CreatedBy,
			&o.Subtotal, &o.DiscountAmount, &o.VATAmount, &o.TotalAmount,
			&o.PaymentMethod, &o.PaymentAmount, &o.ChangeAmount,
			&o.Status, &o.IsSynced, &o.SyncedAt, &o.ClientID, &o.Notes,
			&o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	return &OrderListResponse{
		Orders:   orders,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}
