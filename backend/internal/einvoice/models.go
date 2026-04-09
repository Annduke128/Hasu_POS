package einvoice

import "time"

// EInvoicePreview represents a mock e-invoice preview
type EInvoicePreview struct {
	ID            string         `json:"id"`
	OrderID       string         `json:"order_id"`
	BranchID      string         `json:"branch_id"`
	InvoiceNumber *string        `json:"invoice_number,omitempty"`
	BuyerName     string         `json:"buyer_name"`
	BuyerTaxCode  *string        `json:"buyer_tax_code,omitempty"`
	BuyerAddress  *string        `json:"buyer_address,omitempty"`
	InvoiceData   map[string]any `json:"invoice_data"`
	Status        string         `json:"status"` // draft, previewed
	CreatedBy     *string        `json:"created_by,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// InvoiceLineItem is a line in the invoice snapshot
type InvoiceLineItem struct {
	ProductName    string  `json:"product_name"`
	ProductSKU     string  `json:"product_sku"`
	Quantity       float64 `json:"quantity"`
	UnitPrice      float64 `json:"unit_price"`
	DiscountAmount float64 `json:"discount_amount"`
	VATRate        float64 `json:"vat_rate"`
	VATAmount      float64 `json:"vat_amount"`
	LineTotal      float64 `json:"line_total"`
}

// InvoiceSnapshot is the JSONB content stored in invoice_data
type InvoiceSnapshot struct {
	OrderNumber    string            `json:"order_number"`
	BranchName     string            `json:"branch_name"`
	BranchCode     string            `json:"branch_code"`
	BranchAddress  string            `json:"branch_address,omitempty"`
	SellerName     string            `json:"seller_name"`
	Items          []InvoiceLineItem `json:"items"`
	Subtotal       float64           `json:"subtotal"`
	DiscountAmount float64           `json:"discount_amount"`
	VATAmount      float64           `json:"vat_amount"`
	TotalAmount    float64           `json:"total_amount"`
	PaymentMethod  string            `json:"payment_method"`
	CreatedAt      string            `json:"created_at"`
}

// ---------- Requests ----------

// CreatePreviewRequest is the request to create an e-invoice preview
type CreatePreviewRequest struct {
	OrderID      string  `json:"order_id"`
	BuyerName    *string `json:"buyer_name,omitempty"` // defaults to "Khách lẻ"
	BuyerTaxCode *string `json:"buyer_tax_code,omitempty"`
	BuyerAddress *string `json:"buyer_address,omitempty"`
}

// PreviewListParams for listing e-invoice previews
type PreviewListParams struct {
	BranchID string `json:"branch_id"`
	OrderID  string `json:"order_id"` // filter by order
	Status   string `json:"status"`   // draft, previewed
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// PreviewListResponse is paginated preview list
type PreviewListResponse struct {
	Previews []EInvoicePreview `json:"previews"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}
