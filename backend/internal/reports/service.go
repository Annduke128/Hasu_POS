package reports

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Service handles report generation and CSV export
type Service struct {
	db *pgxpool.Pool
}

// NewService creates a new reports service
func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// ---------- Sales Report ----------

// GetSalesReport returns sales data aggregated by day or month
func (s *Service) GetSalesReport(ctx context.Context, params SalesReportParams) (*SalesReportResponse, error) {
	if params.DateFrom == "" || params.DateTo == "" {
		return nil, fmt.Errorf("date_from and date_to are required")
	}
	if params.GroupBy == "" {
		params.GroupBy = "day"
	}
	if params.GroupBy != "day" && params.GroupBy != "month" {
		return nil, fmt.Errorf("group_by must be 'day' or 'month'")
	}

	var truncExpr string
	var fmtExpr string
	if params.GroupBy == "day" {
		truncExpr = "DATE(o.created_at)"
		fmtExpr = "TO_CHAR(DATE(o.created_at), 'YYYY-MM-DD')"
	} else {
		truncExpr = "DATE_TRUNC('month', o.created_at)"
		fmtExpr = "TO_CHAR(DATE_TRUNC('month', o.created_at), 'YYYY-MM')"
	}

	// Build query for order aggregation per period
	branchFilter := ""
	args := []interface{}{params.DateFrom, params.DateTo}
	argIdx := 3

	if params.BranchID != "" {
		branchFilter = fmt.Sprintf(" AND o.branch_id = $%d", argIdx)
		args = append(args, params.BranchID)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT
			%s AS period,
			COUNT(*) AS order_count,
			COALESCE(SUM(o.subtotal), 0) AS gross_sales,
			COALESCE(SUM(o.discount_amount), 0) AS total_discount,
			COALESCE(SUM(o.vat_amount), 0) AS total_vat,
			COALESCE(SUM(o.total_amount), 0) AS net_sales,
			COALESCE(SUM(CASE WHEN o.payment_method = 'cash' THEN o.total_amount ELSE 0 END), 0) AS cash_amount,
			COALESCE(SUM(CASE WHEN o.payment_method = 'transfer' THEN o.total_amount ELSE 0 END), 0) AS transfer_amount,
			COALESCE(SUM(CASE WHEN o.payment_method = 'card' THEN o.total_amount ELSE 0 END), 0) AS card_amount
		FROM orders o
		WHERE o.created_at >= $1::date
		  AND o.created_at < ($2::date + INTERVAL '1 day')
		  %s
		GROUP BY %s
		ORDER BY %s
	`, fmtExpr, branchFilter, truncExpr, truncExpr)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}
	defer rows.Close()

	var breakdown []SalesSummary
	var summary SalesSummary

	for rows.Next() {
		var ss SalesSummary
		if err := rows.Scan(
			&ss.Period, &ss.OrderCount,
			&ss.GrossSales, &ss.TotalDiscount, &ss.TotalVAT, &ss.NetSales,
			&ss.CashAmount, &ss.TransferAmount, &ss.CardAmount,
		); err != nil {
			return nil, fmt.Errorf("scan order row: %w", err)
		}
		breakdown = append(breakdown, ss)
		summary.OrderCount += ss.OrderCount
		summary.GrossSales += ss.GrossSales
		summary.TotalDiscount += ss.TotalDiscount
		summary.TotalVAT += ss.TotalVAT
		summary.NetSales += ss.NetSales
		summary.CashAmount += ss.CashAmount
		summary.TransferAmount += ss.TransferAmount
		summary.CardAmount += ss.CardAmount
	}

	// Fetch return totals for the same period
	returnQuery := `
		SELECT
			COUNT(*) AS return_count,
			COALESCE(SUM(r.refund_amount), 0) AS total_refunds
		FROM returns r
		WHERE r.created_at >= $1::date
		  AND r.created_at < ($2::date + INTERVAL '1 day')
	`
	returnArgs := []interface{}{params.DateFrom, params.DateTo}
	if params.BranchID != "" {
		returnQuery += " AND r.branch_id = $3"
		returnArgs = append(returnArgs, params.BranchID)
	}

	if err := s.db.QueryRow(ctx, returnQuery, returnArgs...).Scan(
		&summary.ReturnCount, &summary.TotalRefunds,
	); err != nil {
		return nil, fmt.Errorf("query returns: %w", err)
	}

	summary.Revenue = summary.NetSales - summary.TotalRefunds
	summary.Period = "total"

	return &SalesReportResponse{
		BranchID:  params.BranchID,
		DateFrom:  params.DateFrom,
		DateTo:    params.DateTo,
		GroupBy:   params.GroupBy,
		Summary:   summary,
		Breakdown: breakdown,
	}, nil
}

// ---------- HQ Consolidated ----------

// GetConsolidatedReport returns per-branch totals for HQ
func (s *Service) GetConsolidatedReport(ctx context.Context, dateFrom, dateTo string) (*ConsolidatedReportResponse, error) {
	if dateFrom == "" || dateTo == "" {
		return nil, fmt.Errorf("date_from and date_to are required")
	}

	query := `
		SELECT
			o.branch_id,
			b.name AS branch_name,
			b.code AS branch_code,
			COUNT(o.id) AS order_count,
			COALESCE(SUM(o.subtotal), 0) AS gross_sales,
			COALESCE(SUM(o.total_amount), 0) AS net_sales
		FROM orders o
		JOIN branches b ON b.id = o.branch_id
		WHERE o.created_at >= $1::date
		  AND o.created_at < ($2::date + INTERVAL '1 day')
		GROUP BY o.branch_id, b.name, b.code
		ORDER BY b.code
	`

	rows, err := s.db.Query(ctx, query, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("query consolidated orders: %w", err)
	}
	defer rows.Close()

	var branches []BranchSalesSummary
	var total SalesSummary
	total.Period = "total"

	for rows.Next() {
		var bs BranchSalesSummary
		if err := rows.Scan(
			&bs.BranchID, &bs.BranchName, &bs.BranchCode,
			&bs.OrderCount, &bs.GrossSales, &bs.NetSales,
		); err != nil {
			return nil, fmt.Errorf("scan branch row: %w", err)
		}
		total.OrderCount += bs.OrderCount
		total.GrossSales += bs.GrossSales
		total.NetSales += bs.NetSales
		branches = append(branches, bs)
	}

	// Returns per branch
	returnQuery := `
		SELECT
			r.branch_id,
			COUNT(r.id) AS return_count,
			COALESCE(SUM(r.refund_amount), 0) AS refunds
		FROM returns r
		WHERE r.created_at >= $1::date
		  AND r.created_at < ($2::date + INTERVAL '1 day')
		GROUP BY r.branch_id
	`
	retRows, err := s.db.Query(ctx, returnQuery, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("query consolidated returns: %w", err)
	}
	defer retRows.Close()

	returnMap := make(map[string]struct {
		Count   int
		Refunds float64
	})
	for retRows.Next() {
		var bid string
		var cnt int
		var refunds float64
		if err := retRows.Scan(&bid, &cnt, &refunds); err != nil {
			return nil, fmt.Errorf("scan return row: %w", err)
		}
		returnMap[bid] = struct {
			Count   int
			Refunds float64
		}{cnt, refunds}
		total.ReturnCount += cnt
		total.TotalRefunds += refunds
	}

	for i := range branches {
		if r, ok := returnMap[branches[i].BranchID]; ok {
			branches[i].ReturnCount = r.Count
			branches[i].Refunds = r.Refunds
		}
		branches[i].Revenue = branches[i].NetSales - branches[i].Refunds
	}
	total.Revenue = total.NetSales - total.TotalRefunds

	return &ConsolidatedReportResponse{
		DateFrom: dateFrom,
		DateTo:   dateTo,
		Total:    total,
		Branches: branches,
	}, nil
}

// ---------- Negative Stock ----------

// GetNegativeStockReport returns all inventory items with qty < 0
func (s *Service) GetNegativeStockReport(ctx context.Context, branchID string) ([]NegativeStockItem, error) {
	query := `
		SELECT
			i.product_id,
			p.name AS product_name,
			p.sku AS product_sku,
			i.branch_id,
			b.name AS branch_name,
			b.code AS branch_code,
			i.quantity,
			i.updated_at
		FROM inventory i
		JOIN products p ON p.id = i.product_id
		JOIN branches b ON b.id = i.branch_id
		WHERE i.quantity < 0
	`
	args := []interface{}{}
	if branchID != "" {
		query += " AND i.branch_id = $1"
		args = append(args, branchID)
	}
	query += " ORDER BY i.quantity ASC"

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query negative stock: %w", err)
	}
	defer rows.Close()

	var items []NegativeStockItem
	for rows.Next() {
		var item NegativeStockItem
		if err := rows.Scan(
			&item.ProductID, &item.ProductName, &item.ProductSKU,
			&item.BranchID, &item.BranchName, &item.BranchCode,
			&item.Quantity, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan negative stock: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// ---------- CSV Export ----------

// ExportOrdersCSV writes orders as CSV to the given writer
func (s *Service) ExportOrdersCSV(ctx context.Context, w io.Writer, params ExportParams) error {
	query := `
		SELECT
			o.order_number, b.code AS branch_code, b.name AS branch_name,
			o.subtotal, o.discount_amount, o.vat_amount, o.total_amount,
			o.payment_method, o.payment_amount, o.change_amount,
			o.status, o.created_at
		FROM orders o
		JOIN branches b ON b.id = o.branch_id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if params.BranchID != "" {
		query += fmt.Sprintf(" AND o.branch_id = $%d", argIdx)
		args = append(args, params.BranchID)
		argIdx++
	}
	if params.DateFrom != "" {
		query += fmt.Sprintf(" AND o.created_at >= $%d::date", argIdx)
		args = append(args, params.DateFrom)
		argIdx++
	}
	if params.DateTo != "" {
		query += fmt.Sprintf(" AND o.created_at < ($%d::date + INTERVAL '1 day')", argIdx)
		args = append(args, params.DateTo)
		argIdx++
	}
	query += " ORDER BY o.created_at DESC"

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("query orders csv: %w", err)
	}
	defer rows.Close()

	cw := csv.NewWriter(w)
	defer cw.Flush()

	// Header
	_ = cw.Write([]string{
		"order_number", "branch_code", "branch_name",
		"subtotal", "discount_amount", "vat_amount", "total_amount",
		"payment_method", "payment_amount", "change_amount",
		"status", "created_at",
	})

	for rows.Next() {
		var orderNum, brCode, brName, pm, status string
		var subtotal, discount, vat, total, payAmt, changeAmt float64
		var createdAt time.Time
		if err := rows.Scan(
			&orderNum, &brCode, &brName,
			&subtotal, &discount, &vat, &total,
			&pm, &payAmt, &changeAmt,
			&status, &createdAt,
		); err != nil {
			return fmt.Errorf("scan order csv: %w", err)
		}
		_ = cw.Write([]string{
			orderNum, brCode, brName,
			fmt.Sprintf("%.2f", subtotal), fmt.Sprintf("%.2f", discount),
			fmt.Sprintf("%.2f", vat), fmt.Sprintf("%.2f", total),
			pm, fmt.Sprintf("%.2f", payAmt), fmt.Sprintf("%.2f", changeAmt),
			status, createdAt.Format(time.RFC3339),
		})
	}

	return nil
}

// ExportReturnsCSV writes returns as CSV
func (s *Service) ExportReturnsCSV(ctx context.Context, w io.Writer, params ExportParams) error {
	query := `
		SELECT
			r.return_number, r.order_id, b.code AS branch_code, b.name AS branch_name,
			r.subtotal, r.discount_adjustment, r.vat_adjustment, r.refund_amount,
			r.refund_method, r.reason, r.created_at
		FROM returns r
		JOIN branches b ON b.id = r.branch_id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if params.BranchID != "" {
		query += fmt.Sprintf(" AND r.branch_id = $%d", argIdx)
		args = append(args, params.BranchID)
		argIdx++
	}
	if params.DateFrom != "" {
		query += fmt.Sprintf(" AND r.created_at >= $%d::date", argIdx)
		args = append(args, params.DateFrom)
		argIdx++
	}
	if params.DateTo != "" {
		query += fmt.Sprintf(" AND r.created_at < ($%d::date + INTERVAL '1 day')", argIdx)
		args = append(args, params.DateTo)
		argIdx++
	}
	query += " ORDER BY r.created_at DESC"

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("query returns csv: %w", err)
	}
	defer rows.Close()

	cw := csv.NewWriter(w)
	defer cw.Flush()

	_ = cw.Write([]string{
		"return_number", "order_id", "branch_code", "branch_name",
		"subtotal", "discount_adjustment", "vat_adjustment", "refund_amount",
		"refund_method", "reason", "created_at",
	})

	for rows.Next() {
		var retNum, orderID, brCode, brName, refMethod string
		var reason *string
		var subtotal, discAdj, vatAdj, refund float64
		var createdAt time.Time
		if err := rows.Scan(
			&retNum, &orderID, &brCode, &brName,
			&subtotal, &discAdj, &vatAdj, &refund,
			&refMethod, &reason, &createdAt,
		); err != nil {
			return fmt.Errorf("scan return csv: %w", err)
		}
		reasonStr := ""
		if reason != nil {
			reasonStr = *reason
		}
		_ = cw.Write([]string{
			retNum, orderID, brCode, brName,
			fmt.Sprintf("%.2f", subtotal), fmt.Sprintf("%.2f", discAdj),
			fmt.Sprintf("%.2f", vatAdj), fmt.Sprintf("%.2f", refund),
			refMethod, reasonStr, createdAt.Format(time.RFC3339),
		})
	}

	return nil
}

// ExportInventoryCSV writes inventory as CSV
func (s *Service) ExportInventoryCSV(ctx context.Context, w io.Writer, params ExportParams) error {
	query := `
		SELECT
			p.sku, p.name AS product_name, b.code AS branch_code, b.name AS branch_name,
			i.quantity, i.updated_at
		FROM inventory i
		JOIN products p ON p.id = i.product_id
		JOIN branches b ON b.id = i.branch_id
		WHERE 1=1
	`
	args := []interface{}{}
	if params.BranchID != "" {
		query += " AND i.branch_id = $1"
		args = append(args, params.BranchID)
	}
	query += " ORDER BY b.code, p.sku"

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("query inventory csv: %w", err)
	}
	defer rows.Close()

	cw := csv.NewWriter(w)
	defer cw.Flush()

	_ = cw.Write([]string{"sku", "product_name", "branch_code", "branch_name", "quantity", "updated_at"})

	for rows.Next() {
		var sku, pName, brCode, brName string
		var qty float64
		var updatedAt time.Time
		if err := rows.Scan(&sku, &pName, &brCode, &brName, &qty, &updatedAt); err != nil {
			return fmt.Errorf("scan inventory csv: %w", err)
		}
		_ = cw.Write([]string{
			sku, pName, brCode, brName,
			fmt.Sprintf("%.2f", qty), updatedAt.Format(time.RFC3339),
		})
	}

	return nil
}

// ExportProductsCSV writes products + branch prices as CSV
func (s *Service) ExportProductsCSV(ctx context.Context, w io.Writer) error {
	query := `
		SELECT
			p.sku, p.name, p.barcode, p.category,
			p.base_price, p.vat_rate, p.vat_included, p.is_active,
			COALESCE(b.code, '') AS branch_code,
			COALESCE(bp.price, p.base_price) AS effective_price
		FROM products p
		LEFT JOIN branch_prices bp ON bp.product_id = p.id
		LEFT JOIN branches b ON b.id = bp.branch_id
		ORDER BY p.sku, b.code
	`
	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return fmt.Errorf("query products csv: %w", err)
	}
	defer rows.Close()

	cw := csv.NewWriter(w)
	defer cw.Flush()

	_ = cw.Write([]string{
		"sku", "name", "barcode", "category",
		"base_price", "vat_rate", "vat_included", "is_active",
		"branch_code", "effective_price",
	})

	for rows.Next() {
		var sku, name, category, brCode string
		var barcode *string
		var basePrice, vatRate, effectivePrice float64
		var vatIncluded, isActive bool
		if err := rows.Scan(
			&sku, &name, &barcode, &category,
			&basePrice, &vatRate, &vatIncluded, &isActive,
			&brCode, &effectivePrice,
		); err != nil {
			return fmt.Errorf("scan product csv: %w", err)
		}
		barcodeStr := ""
		if barcode != nil {
			barcodeStr = *barcode
		}
		_ = cw.Write([]string{
			sku, name, barcodeStr, category,
			fmt.Sprintf("%.2f", basePrice), fmt.Sprintf("%.2f", vatRate),
			fmt.Sprintf("%t", vatIncluded), fmt.Sprintf("%t", isActive),
			brCode, fmt.Sprintf("%.2f", effectivePrice),
		})
	}

	return nil
}

// ExportPromotionsCSV writes promotions as CSV
func (s *Service) ExportPromotionsCSV(ctx context.Context, w io.Writer) error {
	query := `
		SELECT
			p.code, p.name, p.promo_type, p.scope, p.discount_type, p.discount_value,
			p.min_qty, p.min_order_amount, p.is_active,
			p.start_date, p.end_date, p.created_at
		FROM promotions p
		ORDER BY p.created_at DESC
	`
	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return fmt.Errorf("query promotions csv: %w", err)
	}
	defer rows.Close()

	cw := csv.NewWriter(w)
	defer cw.Flush()

	_ = cw.Write([]string{
		"code", "name", "promo_type", "scope", "discount_type", "discount_value",
		"min_qty", "min_order_amount", "is_active",
		"start_date", "end_date", "created_at",
	})

	for rows.Next() {
		var code, name, promoType, scope, discType string
		var discValue float64
		var minQty *int
		var minOrderAmt *float64
		var isActive bool
		var startDate, endDate *time.Time
		var createdAt time.Time
		if err := rows.Scan(
			&code, &name, &promoType, &scope, &discType, &discValue,
			&minQty, &minOrderAmt, &isActive,
			&startDate, &endDate, &createdAt,
		); err != nil {
			return fmt.Errorf("scan promotion csv: %w", err)
		}
		minQtyStr := ""
		if minQty != nil {
			minQtyStr = fmt.Sprintf("%d", *minQty)
		}
		minOrdStr := ""
		if minOrderAmt != nil {
			minOrdStr = fmt.Sprintf("%.2f", *minOrderAmt)
		}
		sdStr := ""
		if startDate != nil {
			sdStr = startDate.Format(time.RFC3339)
		}
		edStr := ""
		if endDate != nil {
			edStr = endDate.Format(time.RFC3339)
		}
		_ = cw.Write([]string{
			code, name, promoType, scope, discType, fmt.Sprintf("%.2f", discValue),
			minQtyStr, minOrdStr, fmt.Sprintf("%t", isActive),
			sdStr, edStr, createdAt.Format(time.RFC3339),
		})
	}

	return nil
}

// ExportNegativeStockCSV writes negative stock items as CSV
func (s *Service) ExportNegativeStockCSV(ctx context.Context, w io.Writer) error {
	items, err := s.GetNegativeStockReport(ctx, "")
	if err != nil {
		return err
	}

	cw := csv.NewWriter(w)
	defer cw.Flush()

	_ = cw.Write([]string{
		"product_sku", "product_name", "branch_code", "branch_name", "quantity", "updated_at",
	})

	for _, item := range items {
		_ = cw.Write([]string{
			item.ProductSKU, item.ProductName, item.BranchCode, item.BranchName,
			fmt.Sprintf("%.2f", item.Quantity), item.UpdatedAt.Format(time.RFC3339),
		})
	}

	return nil
}
