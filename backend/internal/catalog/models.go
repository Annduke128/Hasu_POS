package catalog

import (
	"time"
)

// Product represents a product in the catalog
type Product struct {
	ID            string    `json:"id"`
	SKU           string    `json:"sku"`
	Barcode       *string   `json:"barcode,omitempty"`
	Name          string    `json:"name"`
	Description   *string   `json:"description,omitempty"`
	Category      *string   `json:"category,omitempty"`
	Unit          string    `json:"unit"`
	BasePrice     float64   `json:"base_price"`
	CostPrice     float64   `json:"cost_price"`
	VATRate       float64   `json:"vat_rate"`
	VATIncluded   bool      `json:"vat_included"`
	OwnerType     string    `json:"owner_type"`
	OwnerBranchID *string   `json:"owner_branch_id,omitempty"`
	IsActive      bool      `json:"is_active"`
	ImageURL      *string   `json:"image_url,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ProductWithPrice includes branch-specific pricing information
type ProductWithPrice struct {
	Product
	BranchPrice    *float64 `json:"branch_price,omitempty"`     // Branch override price (nil = use base_price)
	EffectivePrice float64  `json:"effective_price"`            // Resolved price (branch override or base)
	PriceExVAT     float64  `json:"price_ex_vat"`               // Price excluding VAT
	PriceIncVAT    float64  `json:"price_inc_vat"`              // Price including VAT
	VATAmount      float64  `json:"vat_amount"`                 // VAT component
}

// BranchPrice represents a branch-specific price override
type BranchPrice struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	BranchID  string    `json:"branch_id"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateProductRequest is the input for creating a product
type CreateProductRequest struct {
	SKU           string   `json:"sku"`
	Barcode       *string  `json:"barcode,omitempty"`
	Name          string   `json:"name"`
	Description   *string  `json:"description,omitempty"`
	Category      *string  `json:"category,omitempty"`
	Unit          string   `json:"unit"`
	BasePrice     float64  `json:"base_price"`
	CostPrice     float64  `json:"cost_price"`
	VATRate       float64  `json:"vat_rate"`
	VATIncluded   bool     `json:"vat_included"`
	OwnerType     string   `json:"owner_type"`      // "hq" or "local"
	OwnerBranchID *string  `json:"owner_branch_id,omitempty"` // required when owner_type=local
	ImageURL      *string  `json:"image_url,omitempty"`
}

// UpdateProductRequest is the input for updating a product
type UpdateProductRequest struct {
	SKU         *string  `json:"sku,omitempty"`
	Barcode     *string  `json:"barcode,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Category    *string  `json:"category,omitempty"`
	Unit        *string  `json:"unit,omitempty"`
	BasePrice   *float64 `json:"base_price,omitempty"`
	CostPrice   *float64 `json:"cost_price,omitempty"`
	VATRate     *float64 `json:"vat_rate,omitempty"`
	VATIncluded *bool    `json:"vat_included,omitempty"`
	IsActive    *bool    `json:"is_active,omitempty"`
	ImageURL    *string  `json:"image_url,omitempty"`
}

// SetBranchPriceRequest is the input for setting a branch price override
type SetBranchPriceRequest struct {
	Price float64 `json:"price"`
}

// ProductListParams holds query parameters for listing products
type ProductListParams struct {
	BranchID string
	Search   string // search by SKU, barcode, or name
	Category string
	Active   *bool  // nil = all, true = active only, false = inactive only
	Page     int
	PageSize int
}

// ProductListResponse is the paginated product list response
type ProductListResponse struct {
	Products []ProductWithPrice `json:"products"`
	Total    int                `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// CalculateVAT computes VAT breakdown for a given price and VAT settings
func CalculateVAT(price float64, vatRate float64, vatIncluded bool) (priceExVAT, priceIncVAT, vatAmount float64) {
	rate := vatRate / 100.0
	if vatIncluded {
		// Price already includes VAT
		priceIncVAT = price
		priceExVAT = price / (1 + rate)
		vatAmount = priceIncVAT - priceExVAT
	} else {
		// Price excludes VAT
		priceExVAT = price
		vatAmount = price * rate
		priceIncVAT = price + vatAmount
	}
	// Round to 2 decimal places
	priceExVAT = roundTo2(priceExVAT)
	priceIncVAT = roundTo2(priceIncVAT)
	vatAmount = roundTo2(vatAmount)
	return
}

func roundTo2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
