package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Service handles offline sync operations.
type Service struct {
	db *pgxpool.Pool
}

// NewService creates a new sync service.
func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// Push processes a batch of offline operations from a branch POS.
// Uses LWW (last-write-wins) by client_timestamp for conflict resolution.
func (s *Service) Push(ctx context.Context, branchID string, req PushRequest) (*PushResponse, error) {
	resp := &PushResponse{
		Results: make([]PushResultItem, 0, len(req.Operations)),
	}

	for _, op := range req.Operations {
		result := s.processOperation(ctx, branchID, op)
		resp.Results = append(resp.Results, result)
		switch result.Status {
		case "completed":
			resp.Completed++
		case "failed":
			resp.Failed++
		case "conflict":
			resp.Conflicts++
		}
	}

	return resp, nil
}

// processOperation handles a single sync operation with LWW.
func (s *Service) processOperation(ctx context.Context, branchID string, op PushOperation) PushResultItem {
	now := time.Now()

	// Check for duplicate by entity_id (already completed)
	var exists bool
	err := s.db.QueryRow(ctx,
		`SELECT EXISTS(
			SELECT 1 FROM sync_queue 
			WHERE branch_id = $1 AND entity_type = $2 AND entity_id = $3 
			AND status = 'completed'
		)`,
		branchID, op.EntityType, op.EntityID,
	).Scan(&exists)
	if err == nil && exists {
		return PushResultItem{
			EntityID: op.EntityID,
			Status:   "completed",
			ServerTS: now,
		}
	}

	// LWW: check if server has a newer version
	var serverTS *time.Time
	_ = s.db.QueryRow(ctx,
		`SELECT client_timestamp FROM sync_queue 
		 WHERE branch_id = $1 AND entity_type = $2 AND entity_id = $3 
		 AND status = 'completed'
		 ORDER BY client_timestamp DESC LIMIT 1`,
		branchID, op.EntityType, op.EntityID,
	).Scan(&serverTS)

	if serverTS != nil && serverTS.After(op.ClientTimestamp) {
		// Server has newer data — conflict
		_, _ = s.db.Exec(ctx,
			`INSERT INTO sync_queue (branch_id, entity_type, entity_id, operation, payload, client_timestamp, server_timestamp, status)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, 'conflict')`,
			branchID, op.EntityType, op.EntityID, op.Operation,
			mustJSON(op.Payload), op.ClientTimestamp, now,
		)
		return PushResultItem{
			EntityID: op.EntityID,
			Status:   "conflict",
			Error:    "server has newer version (LWW)",
			ServerTS: now,
		}
	}

	// Process the operation
	payloadJSON := mustJSON(op.Payload)

	switch op.EntityType {
	case "order":
		err = s.processOrderSync(ctx, branchID, op)
	case "return":
		err = s.processReturnSync(ctx, branchID, op)
	case "inventory_adjustment":
		err = nil // adjustments already applied locally
	default:
		err = fmt.Errorf("unknown entity type: %s", op.EntityType)
	}

	status := "completed"
	errMsg := ""
	if err != nil {
		status = "failed"
		errMsg = err.Error()
	}

	// Record in sync queue
	_, _ = s.db.Exec(ctx,
		`INSERT INTO sync_queue (branch_id, entity_type, entity_id, operation, payload, client_timestamp, server_timestamp, status, error_message)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''))`,
		branchID, op.EntityType, op.EntityID, op.Operation,
		payloadJSON, op.ClientTimestamp, now, status, errMsg,
	)

	result := PushResultItem{
		EntityID: op.EntityID,
		Status:   status,
		ServerTS: now,
	}
	if errMsg != "" {
		result.Error = errMsg
	}
	return result
}

// processOrderSync marks an offline order as synced.
func (s *Service) processOrderSync(ctx context.Context, branchID string, op PushOperation) error {
	if op.Operation != "create" {
		return fmt.Errorf("only 'create' operation supported for orders")
	}
	_, err := s.db.Exec(ctx,
		`UPDATE orders SET is_synced = TRUE, synced_at = NOW() 
		 WHERE id = $1 AND branch_id = $2 AND is_synced = FALSE`,
		op.EntityID, branchID,
	)
	return err
}

// processReturnSync marks an offline return as synced.
func (s *Service) processReturnSync(ctx context.Context, branchID string, op PushOperation) error {
	if op.Operation != "create" {
		return fmt.Errorf("only 'create' operation supported for returns")
	}
	_, err := s.db.Exec(ctx,
		`UPDATE returns SET is_synced = TRUE, synced_at = NOW() 
		 WHERE id = $1 AND branch_id = $2 AND is_synced = FALSE`,
		op.EntityID, branchID,
	)
	return err
}

// Pull returns entities updated since the given timestamp for a branch.
// The POS uses this to refresh its local IndexedDB cache.
func (s *Service) Pull(ctx context.Context, branchID string, req PullRequest) (*PullResponse, error) {
	resp := &PullResponse{
		Entities:  make([]PullEntity, 0),
		Timestamp: time.Now(),
	}

	since := time.Time{}
	if req.Since != nil {
		since = *req.Since
	}

	const limit = 200

	// Pull updated products
	if req.EntityType == nil || *req.EntityType == "product" {
		rows, err := s.db.Query(ctx,
			`SELECT p.id, p.updated_at, row_to_json(p.*) 
			 FROM products p WHERE p.updated_at > $1 AND p.is_active = TRUE
			 ORDER BY p.updated_at LIMIT $2`,
			since, limit,
		)
		if err != nil {
			return nil, fmt.Errorf("pull products: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var e PullEntity
			var data json.RawMessage
			if err := rows.Scan(&e.EntityID, &e.UpdatedAt, &data); err != nil {
				continue
			}
			e.EntityType = "product"
			e.Operation = "update"
			e.Data = data
			resp.Entities = append(resp.Entities, e)
		}
	}

	// Pull updated branch prices
	if req.EntityType == nil || *req.EntityType == "branch_price" {
		rows, err := s.db.Query(ctx,
			`SELECT bp.id, bp.updated_at, row_to_json(bp.*) 
			 FROM branch_prices bp WHERE bp.branch_id = $1 AND bp.updated_at > $2
			 ORDER BY bp.updated_at LIMIT $3`,
			branchID, since, limit,
		)
		if err != nil {
			return nil, fmt.Errorf("pull branch_prices: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var e PullEntity
			var data json.RawMessage
			if err := rows.Scan(&e.EntityID, &e.UpdatedAt, &data); err != nil {
				continue
			}
			e.EntityType = "branch_price"
			e.Operation = "update"
			e.Data = data
			resp.Entities = append(resp.Entities, e)
		}
	}

	// Pull updated promotions (active for this branch or global)
	if req.EntityType == nil || *req.EntityType == "promotion" {
		rows, err := s.db.Query(ctx,
			`SELECT p.id, p.updated_at, row_to_json(p.*) 
			 FROM promotions p 
			 WHERE p.updated_at > $1 AND (p.branch_id IS NULL OR p.branch_id = $2)
			 ORDER BY p.updated_at LIMIT $3`,
			since, branchID, limit,
		)
		if err != nil {
			return nil, fmt.Errorf("pull promotions: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var e PullEntity
			var data json.RawMessage
			if err := rows.Scan(&e.EntityID, &e.UpdatedAt, &data); err != nil {
				continue
			}
			e.EntityType = "promotion"
			e.Operation = "update"
			e.Data = data
			resp.Entities = append(resp.Entities, e)
		}
	}

	// Pull updated inventory for this branch
	if req.EntityType == nil || *req.EntityType == "inventory" {
		rows, err := s.db.Query(ctx,
			`SELECT i.id, i.updated_at, row_to_json(i.*) 
			 FROM inventory i WHERE i.branch_id = $1 AND i.updated_at > $2
			 ORDER BY i.updated_at LIMIT $3`,
			branchID, since, limit,
		)
		if err != nil {
			return nil, fmt.Errorf("pull inventory: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var e PullEntity
			var data json.RawMessage
			if err := rows.Scan(&e.EntityID, &e.UpdatedAt, &data); err != nil {
				continue
			}
			e.EntityType = "inventory"
			e.Operation = "update"
			e.Data = data
			resp.Entities = append(resp.Entities, e)
		}
	}

	if len(resp.Entities) >= limit {
		resp.HasMore = true
	}

	return resp, nil
}

// GetStatus returns sync status for a branch.
func (s *Service) GetStatus(ctx context.Context, branchID string) (*SyncStatus, error) {
	status := &SyncStatus{BranchID: branchID}

	err := s.db.QueryRow(ctx,
		`SELECT 
			COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'conflict' THEN 1 ELSE 0 END), 0)
		 FROM sync_queue WHERE branch_id = $1`,
		branchID,
	).Scan(&status.PendingCount, &status.FailedCount, &status.ConflictCount)
	if err != nil {
		return nil, fmt.Errorf("get sync status: %w", err)
	}

	_ = s.db.QueryRow(ctx,
		`SELECT MAX(server_timestamp) FROM sync_queue 
		 WHERE branch_id = $1 AND status = 'completed'`,
		branchID,
	).Scan(&status.LastSyncAt)

	return status, nil
}

// ListQueue returns paginated sync queue items for a branch.
func (s *Service) ListQueue(ctx context.Context, params QueueListParams) (*QueueListResponse, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}
	offset := (params.Page - 1) * params.PageSize

	// Count
	countQuery := `SELECT COUNT(*) FROM sync_queue WHERE branch_id = $1`
	args := []any{params.BranchID}
	argIdx := 2

	if params.Status != nil {
		countQuery += fmt.Sprintf(` AND status = $%d`, argIdx)
		args = append(args, *params.Status)
		argIdx++
	}
	if params.EntityType != nil {
		countQuery += fmt.Sprintf(` AND entity_type = $%d`, argIdx)
		args = append(args, *params.EntityType)
		argIdx++
	}

	var total int
	if err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count sync queue: %w", err)
	}

	// Query items
	query := `SELECT id, branch_id, entity_type, entity_id, operation, payload, 
			  client_timestamp, server_timestamp, status, error_message, retry_count, created_at
			  FROM sync_queue WHERE branch_id = $1`
	qArgs := []any{params.BranchID}
	qIdx := 2

	if params.Status != nil {
		query += fmt.Sprintf(` AND status = $%d`, qIdx)
		qArgs = append(qArgs, *params.Status)
		qIdx++
	}
	if params.EntityType != nil {
		query += fmt.Sprintf(` AND entity_type = $%d`, qIdx)
		qArgs = append(qArgs, *params.EntityType)
		qIdx++
	}

	query += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, qIdx, qIdx+1)
	qArgs = append(qArgs, params.PageSize, offset)

	rows, err := s.db.Query(ctx, query, qArgs...)
	if err != nil {
		return nil, fmt.Errorf("list sync queue: %w", err)
	}
	defer rows.Close()

	items := make([]SyncQueueItem, 0)
	for rows.Next() {
		var item SyncQueueItem
		var payload json.RawMessage
		if err := rows.Scan(
			&item.ID, &item.BranchID, &item.EntityType, &item.EntityID,
			&item.Operation, &payload, &item.ClientTimestamp, &item.ServerTimestamp,
			&item.Status, &item.ErrorMessage, &item.RetryCount, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan sync queue item: %w", err)
		}
		item.Payload = payload
		items = append(items, item)
	}

	return &QueueListResponse{
		Items: items,
		Total: total,
		Page:  params.Page,
		Pages: int(math.Ceil(float64(total) / float64(params.PageSize))),
	}, nil
}

// RetryFailed retries all failed sync operations for a branch.
func (s *Service) RetryFailed(ctx context.Context, branchID string) (int, error) {
	tag, err := s.db.Exec(ctx,
		`UPDATE sync_queue SET status = 'pending', retry_count = retry_count + 1, error_message = NULL
		 WHERE branch_id = $1 AND status = 'failed'`,
		branchID,
	)
	if err != nil {
		return 0, fmt.Errorf("retry failed: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return b
}
