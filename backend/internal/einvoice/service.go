package einvoice

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Service handles e-invoice preview operations
type Service struct {
	db *pgxpool.Pool
}

// NewService creates a new einvoice service
func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// CreatePreview generates an e-invoice preview from an order
func (s *Service) CreatePreview(ctx context.Context, branchID, accountID string, req CreatePreviewRequest) (*EInvoicePreview, error) {
	if req.OrderID == "" {
		return nil, fmt.Errorf("order_id is required")
	}

	// Verify order exists and belongs to this branch
	var orderNumber, paymentMethod string
	var subtotal, discountAmount, vatAmount, totalAmount float64
	var orderCreatedAt string
	err := s.db.QueryRow(ctx, `
		SELECT order_number, subtotal, discount_amount, vat_amount, total_amount,
		       payment_method, TO_CHAR(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		FROM orders
		WHERE id = $1 AND branch_id = $2
	`, req.OrderID, branchID).Scan(
		&orderNumber, &subtotal, &discountAmount, &vatAmount, &totalAmount,
		&paymentMethod, &orderCreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("order not found or does not belong to this branch")
	}

	// Fetch branch info
	var branchName, branchCode string
	var branchAddress *string
	err = s.db.QueryRow(ctx, `
		SELECT name, code, address FROM branches WHERE id = $1
	`, branchID).Scan(&branchName, &branchCode, &branchAddress)
	if err != nil {
		return nil, fmt.Errorf("branch not found: %w", err)
	}

	// Fetch order items
	rows, err := s.db.Query(ctx, `
		SELECT product_name, product_sku, quantity, unit_price,
		       discount_amount, vat_rate, vat_amount, line_total
		FROM order_items
		WHERE order_id = $1
		ORDER BY created_at
	`, req.OrderID)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	var items []InvoiceLineItem
	for rows.Next() {
		var li InvoiceLineItem
		if err := rows.Scan(
			&li.ProductName, &li.ProductSKU, &li.Quantity, &li.UnitPrice,
			&li.DiscountAmount, &li.VATRate, &li.VATAmount, &li.LineTotal,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		items = append(items, li)
	}

	// Build invoice snapshot
	addrStr := ""
	if branchAddress != nil {
		addrStr = *branchAddress
	}
	snapshot := InvoiceSnapshot{
		OrderNumber:    orderNumber,
		BranchName:     branchName,
		BranchCode:     branchCode,
		BranchAddress:  addrStr,
		SellerName:     branchName, // seller = branch
		Items:          items,
		Subtotal:       subtotal,
		DiscountAmount: discountAmount,
		VATAmount:      vatAmount,
		TotalAmount:    totalAmount,
		PaymentMethod:  paymentMethod,
		CreatedAt:      orderCreatedAt,
	}

	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		return nil, fmt.Errorf("marshal snapshot: %w", err)
	}

	// Default buyer info
	buyerName := "Khách lẻ"
	if req.BuyerName != nil && *req.BuyerName != "" {
		buyerName = *req.BuyerName
	}

	// Insert preview
	var preview EInvoicePreview
	err = s.db.QueryRow(ctx, `
		INSERT INTO e_invoice_previews (
			order_id, branch_id, buyer_name, buyer_tax_code, buyer_address,
			invoice_data, status, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, 'draft', $7)
		RETURNING id, order_id, branch_id, invoice_number, buyer_name,
		          buyer_tax_code, buyer_address, status, created_by,
		          created_at, updated_at
	`, req.OrderID, branchID, buyerName, req.BuyerTaxCode, req.BuyerAddress,
		snapshotJSON, accountID,
	).Scan(
		&preview.ID, &preview.OrderID, &preview.BranchID, &preview.InvoiceNumber,
		&preview.BuyerName, &preview.BuyerTaxCode, &preview.BuyerAddress,
		&preview.Status, &preview.CreatedBy,
		&preview.CreatedAt, &preview.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert preview: %w", err)
	}

	// Attach the snapshot data
	preview.InvoiceData = make(map[string]any)
	if err := json.Unmarshal(snapshotJSON, &preview.InvoiceData); err != nil {
		return nil, fmt.Errorf("unmarshal snapshot for response: %w", err)
	}

	return &preview, nil
}

// GetPreview retrieves a single e-invoice preview
func (s *Service) GetPreview(ctx context.Context, previewID, branchID string) (*EInvoicePreview, error) {
	var preview EInvoicePreview
	var invoiceDataBytes []byte

	err := s.db.QueryRow(ctx, `
		SELECT id, order_id, branch_id, invoice_number, buyer_name,
		       buyer_tax_code, buyer_address, invoice_data, status,
		       created_by, created_at, updated_at
		FROM e_invoice_previews
		WHERE id = $1 AND branch_id = $2
	`, previewID, branchID).Scan(
		&preview.ID, &preview.OrderID, &preview.BranchID, &preview.InvoiceNumber,
		&preview.BuyerName, &preview.BuyerTaxCode, &preview.BuyerAddress,
		&invoiceDataBytes, &preview.Status,
		&preview.CreatedBy, &preview.CreatedAt, &preview.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("preview not found")
	}

	preview.InvoiceData = make(map[string]any)
	if err := json.Unmarshal(invoiceDataBytes, &preview.InvoiceData); err != nil {
		return nil, fmt.Errorf("unmarshal invoice data: %w", err)
	}

	return &preview, nil
}

// MarkPreviewed transitions a preview from draft to previewed
func (s *Service) MarkPreviewed(ctx context.Context, previewID, branchID string) (*EInvoicePreview, error) {
	// Check current status
	var currentStatus string
	err := s.db.QueryRow(ctx, `
		SELECT status FROM e_invoice_previews
		WHERE id = $1 AND branch_id = $2
	`, previewID, branchID).Scan(&currentStatus)
	if err != nil {
		return nil, fmt.Errorf("preview not found")
	}
	if currentStatus != "draft" {
		return nil, fmt.Errorf("preview is already %s, can only transition from draft", currentStatus)
	}

	// Update status
	_, err = s.db.Exec(ctx, `
		UPDATE e_invoice_previews
		SET status = 'previewed', updated_at = NOW()
		WHERE id = $1 AND branch_id = $2
	`, previewID, branchID)
	if err != nil {
		return nil, fmt.Errorf("update preview status: %w", err)
	}

	return s.GetPreview(ctx, previewID, branchID)
}

// ListPreviews returns paginated e-invoice previews for a branch
func (s *Service) ListPreviews(ctx context.Context, params PreviewListParams) (*PreviewListResponse, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	baseWhere := " WHERE branch_id = $1"
	args := []interface{}{params.BranchID}
	argIdx := 2

	if params.OrderID != "" {
		baseWhere += fmt.Sprintf(" AND order_id = $%d", argIdx)
		args = append(args, params.OrderID)
		argIdx++
	}
	if params.Status != "" {
		baseWhere += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, params.Status)
		argIdx++
	}

	// Count
	var total int
	countQuery := "SELECT COUNT(*) FROM e_invoice_previews" + baseWhere
	if err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count previews: %w", err)
	}

	// Fetch
	offset := (params.Page - 1) * params.PageSize
	fetchQuery := fmt.Sprintf(`
		SELECT id, order_id, branch_id, invoice_number, buyer_name,
		       buyer_tax_code, buyer_address, invoice_data, status,
		       created_by, created_at, updated_at
		FROM e_invoice_previews
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, baseWhere, argIdx, argIdx+1)
	args = append(args, params.PageSize, offset)

	rows, err := s.db.Query(ctx, fetchQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query previews: %w", err)
	}
	defer rows.Close()

	var previews []EInvoicePreview
	for rows.Next() {
		var p EInvoicePreview
		var invoiceDataBytes []byte
		if err := rows.Scan(
			&p.ID, &p.OrderID, &p.BranchID, &p.InvoiceNumber,
			&p.BuyerName, &p.BuyerTaxCode, &p.BuyerAddress,
			&invoiceDataBytes, &p.Status,
			&p.CreatedBy, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan preview: %w", err)
		}
		p.InvoiceData = make(map[string]any)
		_ = json.Unmarshal(invoiceDataBytes, &p.InvoiceData)
		previews = append(previews, p)
	}

	return &PreviewListResponse{
		Previews: previews,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}
