package conflicts

import (
	"encoding/json"
	"time"
)

// SKUConflict represents a conflict between branch and HQ data
type SKUConflict struct {
	ID             string          `json:"id"`
	ProductID      string          `json:"product_id"`
	BranchID       string          `json:"branch_id"`
	ConflictType   string          `json:"conflict_type"` // override or new_local
	OverrideData   json.RawMessage `json:"override_data"`
	OriginalData   json.RawMessage `json:"original_data"`
	Status         string          `json:"status"` // pending, approved, rejected, force_overwritten
	ResolvedBy     *string         `json:"resolved_by,omitempty"`
	ResolvedAt     *time.Time      `json:"resolved_at,omitempty"`
	ResolutionNote *string         `json:"resolution_note,omitempty"`
	CreatedBy      *string         `json:"created_by,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// SKUConflictWithProduct includes product info
type SKUConflictWithProduct struct {
	SKUConflict
	ProductSKU  string `json:"product_sku"`
	ProductName string `json:"product_name"`
	BranchName  string `json:"branch_name"`
}

// CreateOverrideRequest - branch overrides an HQ product field
type CreateOverrideRequest struct {
	ProductID    string                 `json:"product_id"`
	OverrideData map[string]interface{} `json:"override_data"` // fields to override
}

// SubmitLocalSKURequest - branch creates new local SKU, auto-submits to HQ
type SubmitLocalSKURequest struct {
	ProductID string `json:"product_id"` // the local product to submit
}

// ResolveConflictRequest - HQ resolves a conflict
type ResolveConflictRequest struct {
	Action string `json:"action"` // approve, reject, force
	Note   string `json:"note,omitempty"`
}

// ConflictListParams holds query parameters
type ConflictListParams struct {
	BranchID     string
	Status       string // filter by status
	ConflictType string
	Page         int
	PageSize     int
}

// ConflictListResponse is the paginated list
type ConflictListResponse struct {
	Conflicts []SKUConflictWithProduct `json:"conflicts"`
	Total     int                      `json:"total"`
	Page      int                      `json:"page"`
	PageSize  int                      `json:"page_size"`
}
