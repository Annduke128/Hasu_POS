package reports

import "time"

// ---------- Sales Report ----------

// SalesSummary is aggregated sales data for a period
type SalesSummary struct {
	Period         string  `json:"period"` // date or month label
	OrderCount     int     `json:"order_count"`
	ReturnCount    int     `json:"return_count"`
	GrossSales     float64 `json:"gross_sales"` // subtotal before discounts
	TotalDiscount  float64 `json:"total_discount"`
	TotalVAT       float64 `json:"total_vat"`
	NetSales       float64 `json:"net_sales"` // total_amount
	TotalRefunds   float64 `json:"total_refunds"`
	Revenue        float64 `json:"revenue"` // net_sales - refunds
	CashAmount     float64 `json:"cash_amount"`
	TransferAmount float64 `json:"transfer_amount"`
	CardAmount     float64 `json:"card_amount"`
}

// SalesReportParams are filters for the sales report
type SalesReportParams struct {
	BranchID string `json:"branch_id"` // empty = all branches (HQ)
	DateFrom string `json:"date_from"` // YYYY-MM-DD
	DateTo   string `json:"date_to"`   // YYYY-MM-DD
	GroupBy  string `json:"group_by"`  // "day" or "month"
}

// SalesReportResponse is the response for a sales report
type SalesReportResponse struct {
	BranchID  string         `json:"branch_id,omitempty"`
	DateFrom  string         `json:"date_from"`
	DateTo    string         `json:"date_to"`
	GroupBy   string         `json:"group_by"`
	Summary   SalesSummary   `json:"summary"`   // grand totals
	Breakdown []SalesSummary `json:"breakdown"` // per-period
}

// ---------- HQ Consolidated Report ----------

// BranchSalesSummary is per-branch totals for HQ
type BranchSalesSummary struct {
	BranchID    string  `json:"branch_id"`
	BranchName  string  `json:"branch_name"`
	BranchCode  string  `json:"branch_code"`
	OrderCount  int     `json:"order_count"`
	ReturnCount int     `json:"return_count"`
	GrossSales  float64 `json:"gross_sales"`
	NetSales    float64 `json:"net_sales"`
	Refunds     float64 `json:"refunds"`
	Revenue     float64 `json:"revenue"`
}

// ConsolidatedReportResponse is HQ-level report across all branches
type ConsolidatedReportResponse struct {
	DateFrom string               `json:"date_from"`
	DateTo   string               `json:"date_to"`
	Total    SalesSummary         `json:"total"`
	Branches []BranchSalesSummary `json:"branches"`
}

// ---------- Negative Stock ----------

// NegativeStockItem is a product with qty < 0 at a branch
type NegativeStockItem struct {
	ProductID   string    `json:"product_id"`
	ProductName string    `json:"product_name"`
	ProductSKU  string    `json:"product_sku"`
	BranchID    string    `json:"branch_id"`
	BranchName  string    `json:"branch_name"`
	BranchCode  string    `json:"branch_code"`
	Quantity    float64   `json:"quantity"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ---------- CSV Export ----------

// ExportParams are filters for CSV export
type ExportParams struct {
	BranchID string `json:"branch_id"` // empty = all
	DateFrom string `json:"date_from"`
	DateTo   string `json:"date_to"`
}
