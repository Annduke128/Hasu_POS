package sync

import "time"

// SyncQueueItem represents a pending sync operation.
type SyncQueueItem struct {
	ID              string     `json:"id"`
	BranchID        string     `json:"branch_id"`
	EntityType      string     `json:"entity_type"` // order, return, inventory_adjustment
	EntityID        string     `json:"entity_id"`
	Operation       string     `json:"operation"`        // create, update, delete
	Payload         any        `json:"payload"`          // JSONB entity data
	ClientTimestamp time.Time  `json:"client_timestamp"` // LWW timestamp
	ServerTimestamp *time.Time `json:"server_timestamp,omitempty"`
	Status          string     `json:"status"` // pending, processing, completed, failed, conflict
	ErrorMessage    *string    `json:"error_message,omitempty"`
	RetryCount      int        `json:"retry_count"`
	CreatedAt       time.Time  `json:"created_at"`
}

// PushOperation is a single offline operation to push.
type PushOperation struct {
	EntityType      string    `json:"entity_type" validate:"required,oneof=order return inventory_adjustment"`
	EntityID        string    `json:"entity_id" validate:"required"`
	Operation       string    `json:"operation" validate:"required,oneof=create update delete"`
	Payload         any       `json:"payload" validate:"required"`
	ClientTimestamp time.Time `json:"client_timestamp" validate:"required"`
	ClientID        string    `json:"client_id,omitempty"` // for dedup
}

// PushRequest is a batch of offline operations from a branch.
type PushRequest struct {
	Operations []PushOperation `json:"operations" validate:"required,min=1"`
}

// PushResultItem is the result for each pushed operation.
type PushResultItem struct {
	EntityID string    `json:"entity_id"`
	Status   string    `json:"status"` // completed, failed, conflict
	Error    string    `json:"error,omitempty"`
	ServerTS time.Time `json:"server_timestamp"`
}

// PushResponse is the response after processing a push batch.
type PushResponse struct {
	Results   []PushResultItem `json:"results"`
	Completed int              `json:"completed"`
	Failed    int              `json:"failed"`
	Conflicts int              `json:"conflicts"`
}

// PullRequest contains params for pulling updated data.
type PullRequest struct {
	Since      *time.Time `json:"since,omitempty"`       // pull changes since this timestamp
	EntityType *string    `json:"entity_type,omitempty"` // filter by type
}

// PullEntity is a single entity in the pull response.
type PullEntity struct {
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
	Operation  string    `json:"operation"` // create, update, delete
	Data       any       `json:"data"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// PullResponse contains all changes since the requested timestamp.
type PullResponse struct {
	Entities  []PullEntity `json:"entities"`
	Timestamp time.Time    `json:"timestamp"` // server time for next pull
	HasMore   bool         `json:"has_more"`
}

// SyncStatus represents the sync state for a branch.
type SyncStatus struct {
	BranchID      string     `json:"branch_id"`
	PendingCount  int        `json:"pending_count"`
	FailedCount   int        `json:"failed_count"`
	ConflictCount int        `json:"conflict_count"`
	LastSyncAt    *time.Time `json:"last_sync_at,omitempty"`
}

// QueueListParams are filters for listing sync queue items.
type QueueListParams struct {
	BranchID   string  `json:"branch_id"`
	Status     *string `json:"status,omitempty"`
	EntityType *string `json:"entity_type,omitempty"`
	Page       int     `json:"page"`
	PageSize   int     `json:"page_size"`
}

// QueueListResponse is a paginated list of sync queue items.
type QueueListResponse struct {
	Items []SyncQueueItem `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Pages int             `json:"pages"`
}
