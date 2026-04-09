package inventory

import "time"

// Inventory represents stock for a product at a branch
type Inventory struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	BranchID  string    `json:"branch_id"`
	Quantity  float64   `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// InventoryAdjustment represents a stock change log entry
type InventoryAdjustment struct {
	ID             string    `json:"id"`
	ProductID      string    `json:"product_id"`
	BranchID       string    `json:"branch_id"`
	AdjustmentType string    `json:"adjustment_type"`
	QuantityChange float64   `json:"quantity_change"`
	QuantityBefore float64   `json:"quantity_before"`
	QuantityAfter  float64   `json:"quantity_after"`
	Reason         *string   `json:"reason,omitempty"`
	ReferenceID    *string   `json:"reference_id,omitempty"`
	ReferenceType  *string   `json:"reference_type,omitempty"`
	CreatedBy      *string   `json:"created_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// AdjustStockRequest is the input for manual stock adjustment
type AdjustStockRequest struct {
	QuantityChange float64 `json:"quantity_change"` // positive=add, negative=subtract
	Reason         string  `json:"reason"`
}

// ImportStockRequest is the input for setting initial stock
type ImportStockRequest struct {
	Items []ImportStockItem `json:"items"`
}

type ImportStockItem struct {
	ProductID string  `json:"product_id"`
	Quantity  float64 `json:"quantity"`
}

// InventoryListParams holds query parameters
type InventoryListParams struct {
	BranchID     string
	NegativeOnly bool
	Search       string // search by product SKU or name (requires JOIN)
	Page         int
	PageSize     int
}

// InventoryWithProduct includes product info for display
type InventoryWithProduct struct {
	Inventory
	ProductSKU  string  `json:"product_sku"`
	ProductName string  `json:"product_name"`
	Barcode     *string `json:"barcode,omitempty"`
}

// InventoryListResponse is the paginated inventory list
type InventoryListResponse struct {
	Items    []InventoryWithProduct `json:"items"`
	Total    int                    `json:"total"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
}

// AdjustmentListResponse is the paginated adjustment log
type AdjustmentListResponse struct {
	Adjustments []InventoryAdjustment `json:"adjustments"`
	Total       int                   `json:"total"`
	Page        int                   `json:"page"`
	PageSize    int                   `json:"page_size"`
}
