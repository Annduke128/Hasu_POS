package returns

import "time"

// Return represents a return against an order
type Return struct {
	ID                 string     `json:"id"`
	ReturnNumber       string     `json:"return_number"`
	OrderID            string     `json:"order_id"`
	BranchID           string     `json:"branch_id"`
	CreatedBy          string     `json:"created_by"`
	Subtotal           float64    `json:"subtotal"`
	DiscountAdjustment float64    `json:"discount_adjustment"`
	VATAdjustment      float64    `json:"vat_adjustment"`
	RefundAmount       float64    `json:"refund_amount"`
	RefundMethod       string     `json:"refund_method"`
	Reason             *string    `json:"reason,omitempty"`
	IsSynced           bool       `json:"is_synced"`
	SyncedAt           *time.Time `json:"synced_at,omitempty"`
	ClientID           *string    `json:"client_id,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// ReturnItem represents a single item being returned
type ReturnItem struct {
	ID           string    `json:"id"`
	ReturnID     string    `json:"return_id"`
	OrderItemID  string    `json:"order_item_id"`
	ProductID    string    `json:"product_id"`
	Quantity     float64   `json:"quantity"`
	UnitPrice    float64   `json:"unit_price"`
	RefundAmount float64   `json:"refund_amount"`
	CreatedAt    time.Time `json:"created_at"`
}

// ReturnWithItems is a return with its line items
type ReturnWithItems struct {
	Return
	Items []ReturnItem `json:"items"`
}

// ---------- Request / Response ----------

// CreateReturnItemRequest is a single item in a create-return request
type CreateReturnItemRequest struct {
	OrderItemID string  `json:"order_item_id"`
	Quantity    float64 `json:"quantity"`
}

// CreateReturnRequest is the request body for creating a return
type CreateReturnRequest struct {
	OrderID      string                    `json:"order_id"`
	Items        []CreateReturnItemRequest `json:"items"`
	RefundMethod string                    `json:"refund_method"`
	Reason       *string                   `json:"reason,omitempty"`
	// Offline support
	IsSynced *bool   `json:"is_synced,omitempty"`
	ClientID *string `json:"client_id,omitempty"`
}

// ReturnListParams for listing returns
type ReturnListParams struct {
	BranchID string `json:"branch_id"`
	OrderID  string `json:"order_id"` // optional filter
	DateFrom string `json:"date_from"`
	DateTo   string `json:"date_to"`
	Search   string `json:"search"` // return_number
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

// ReturnListResponse is paginated return list
type ReturnListResponse struct {
	Returns  []Return `json:"returns"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"page_size"`
}
