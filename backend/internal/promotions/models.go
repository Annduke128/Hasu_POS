package promotions

import "time"

// Promotion represents a promotion/discount
type Promotion struct {
	ID             string    `json:"id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	Description    *string   `json:"description,omitempty"`
	PromoType      string    `json:"promo_type"`    // supplier or store
	Scope          string    `json:"scope"`         // product or order
	DiscountType   string    `json:"discount_type"` // percentage or fixed_amount
	DiscountValue  float64   `json:"discount_value"`
	MinQuantity    *int      `json:"min_quantity,omitempty"`
	MinOrderAmount *float64  `json:"min_order_amount,omitempty"`
	BranchID       *string   `json:"branch_id,omitempty"` // nil = all branches
	StartDate      time.Time `json:"start_date"`
	EndDate        time.Time `json:"end_date"`
	IsActive       bool      `json:"is_active"`
	CreatedBy      *string   `json:"created_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// PromoRule defines which products a promotion applies to
type PromoRule struct {
	ID          string    `json:"id"`
	PromotionID string    `json:"promotion_id"`
	ProductID   *string   `json:"product_id,omitempty"`
	Category    *string   `json:"category,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// PromotionWithRules includes the rules
type PromotionWithRules struct {
	Promotion
	Rules []PromoRule `json:"rules"`
}

// CreatePromotionRequest is input for creating a promotion
type CreatePromotionRequest struct {
	Code           string                   `json:"code"`
	Name           string                   `json:"name"`
	Description    *string                  `json:"description,omitempty"`
	PromoType      string                   `json:"promo_type"`
	Scope          string                   `json:"scope"`
	DiscountType   string                   `json:"discount_type"`
	DiscountValue  float64                  `json:"discount_value"`
	MinQuantity    *int                     `json:"min_quantity,omitempty"`
	MinOrderAmount *float64                 `json:"min_order_amount,omitempty"`
	BranchID       *string                  `json:"branch_id,omitempty"`
	StartDate      string                   `json:"start_date"` // RFC3339
	EndDate        string                   `json:"end_date"`   // RFC3339
	Rules          []CreatePromoRuleRequest `json:"rules,omitempty"`
}

type CreatePromoRuleRequest struct {
	ProductID *string `json:"product_id,omitempty"`
	Category  *string `json:"category,omitempty"`
}

// UpdatePromotionRequest is input for updating
type UpdatePromotionRequest struct {
	Name           *string  `json:"name,omitempty"`
	Description    *string  `json:"description,omitempty"`
	DiscountValue  *float64 `json:"discount_value,omitempty"`
	MinQuantity    *int     `json:"min_quantity,omitempty"`
	MinOrderAmount *float64 `json:"min_order_amount,omitempty"`
	StartDate      *string  `json:"start_date,omitempty"`
	EndDate        *string  `json:"end_date,omitempty"`
	IsActive       *bool    `json:"is_active,omitempty"`
}

// ToggleRequest toggles active status
type ToggleRequest struct {
	IsActive bool `json:"is_active"`
}

// PromotionListParams holds query parameters
type PromotionListParams struct {
	BranchID  string
	PromoType string // filter by supplier/store
	Scope     string // filter by product/order
	Active    *bool
	Page      int
	PageSize  int
}

// PromotionListResponse is the paginated list
type PromotionListResponse struct {
	Promotions []PromotionWithRules `json:"promotions"`
	Total      int                  `json:"total"`
	Page       int                  `json:"page"`
	PageSize   int                  `json:"page_size"`
}

// ApplicablePromo is a promo resolved for a cart item or order
type ApplicablePromo struct {
	PromotionID    string  `json:"promotion_id"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	PromoType      string  `json:"promo_type"`
	Scope          string  `json:"scope"`
	DiscountType   string  `json:"discount_type"`
	DiscountValue  float64 `json:"discount_value"`
	DiscountAmount float64 `json:"discount_amount"` // calculated actual discount
}

// CartItem is used for promo calculation
type CartItem struct {
	ProductID string  `json:"product_id"`
	Category  string  `json:"category"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"` // price after VAT resolution
	LineTotal float64 `json:"line_total"`
}

// CalculatePromosRequest is input for the promo engine
type CalculatePromosRequest struct {
	BranchID   string     `json:"branch_id"`
	Items      []CartItem `json:"items"`
	OrderTotal float64    `json:"order_total"`
}

// CalculatePromosResponse is the output
type CalculatePromosResponse struct {
	ItemDiscounts map[string]ApplicablePromo `json:"item_discounts"` // productID → best promo
	OrderDiscount *ApplicablePromo           `json:"order_discount,omitempty"`
	TotalDiscount float64                    `json:"total_discount"`
	FinalTotal    float64                    `json:"final_total"`
}
