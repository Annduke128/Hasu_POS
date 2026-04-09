package orders

import "time"

// Order represents a completed sale
type Order struct {
	ID             string     `json:"id"`
	OrderNumber    string     `json:"order_number"`
	BranchID       string     `json:"branch_id"`
	CreatedBy      string     `json:"created_by"`
	Subtotal       float64    `json:"subtotal"`
	DiscountAmount float64    `json:"discount_amount"`
	VATAmount      float64    `json:"vat_amount"`
	TotalAmount    float64    `json:"total_amount"`
	PaymentMethod  string     `json:"payment_method"`
	PaymentAmount  float64    `json:"payment_amount"`
	ChangeAmount   float64    `json:"change_amount"`
	Status         string     `json:"status"`
	IsSynced       bool       `json:"is_synced"`
	SyncedAt       *time.Time `json:"synced_at,omitempty"`
	ClientID       *string    `json:"client_id,omitempty"`
	Notes          *string    `json:"notes,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// OrderItem represents a line item in an order
type OrderItem struct {
	ID             string    `json:"id"`
	OrderID        string    `json:"order_id"`
	ProductID      string    `json:"product_id"`
	ProductName    string    `json:"product_name"`
	ProductSKU     string    `json:"product_sku"`
	Quantity       float64   `json:"quantity"`
	UnitPrice      float64   `json:"unit_price"`
	DiscountAmount float64   `json:"discount_amount"`
	VATRate        float64   `json:"vat_rate"`
	VATIncluded    bool      `json:"vat_included"`
	VATAmount      float64   `json:"vat_amount"`
	LineTotal      float64   `json:"line_total"`
	PromotionID    *string   `json:"promotion_id,omitempty"`
	PromotionName  *string   `json:"promotion_name,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// OrderWithItems is an order with its line items
type OrderWithItems struct {
	Order
	Items []OrderItem `json:"items"`
}

// ---------- Request / Response ----------

// CreateOrderItemRequest is a single item in a create-order request
type CreateOrderItemRequest struct {
	ProductID string  `json:"product_id"`
	Quantity  float64 `json:"quantity"`
	// AllowNegativeStock lets POS confirm selling even if stock goes negative
	AllowNegativeStock bool `json:"allow_negative_stock"`
}

// CreateOrderRequest is the request body for creating a new order
type CreateOrderRequest struct {
	Items         []CreateOrderItemRequest `json:"items"`
	PaymentMethod string                   `json:"payment_method"`
	PaymentAmount float64                  `json:"payment_amount"`
	Notes         *string                  `json:"notes,omitempty"`
	// Offline support
	IsSynced *bool   `json:"is_synced,omitempty"`
	ClientID *string `json:"client_id,omitempty"`
}

// OrderListParams for listing orders with pagination
type OrderListParams struct {
	BranchID string `json:"branch_id"`
	Status   string `json:"status"`    // filter: completed, returned, partially_returned
	DateFrom string `json:"date_from"` // YYYY-MM-DD
	DateTo   string `json:"date_to"`   // YYYY-MM-DD
	Search   string `json:"search"`    // order_number search
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// OrderListResponse is paginated order list
type OrderListResponse struct {
	Orders   []Order `json:"orders"`
	Total    int     `json:"total"`
	Page     int     `json:"page"`
	PageSize int     `json:"page_size"`
}

// StockWarning indicates an item that would go negative
type StockWarning struct {
	ProductID    string  `json:"product_id"`
	ProductName  string  `json:"product_name"`
	CurrentQty   float64 `json:"current_qty"`
	RequestedQty float64 `json:"requested_qty"`
	ResultingQty float64 `json:"resulting_qty"`
}

// CreateOrderResponse includes the order and any stock warnings
type CreateOrderResponse struct {
	Order         *OrderWithItems `json:"order"`
	StockWarnings []StockWarning  `json:"stock_warnings,omitempty"`
}
