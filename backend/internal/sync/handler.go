package sync

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for sync operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new sync handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Push handles POST /api/v1/branches/{branchID}/sync/push
// Accepts a batch of offline operations and processes them.
func (h *Handler) Push(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	if branchID == "" {
		respondError(w, http.StatusBadRequest, "missing branch ID")
		return
	}

	var req PushRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.Operations) == 0 {
		respondError(w, http.StatusBadRequest, "at least one operation required")
		return
	}

	resp, err := h.service.Push(r.Context(), branchID, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// Pull handles GET /api/v1/branches/{branchID}/sync/pull
// Returns entities updated since the given timestamp.
func (h *Handler) Pull(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	if branchID == "" {
		respondError(w, http.StatusBadRequest, "missing branch ID")
		return
	}

	req := PullRequest{}
	if sinceStr := r.URL.Query().Get("since"); sinceStr != "" {
		t, err := time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid 'since' timestamp, use RFC3339 format")
			return
		}
		req.Since = &t
	}
	if et := r.URL.Query().Get("entity_type"); et != "" {
		req.EntityType = &et
	}

	resp, err := h.service.Pull(r.Context(), branchID, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// GetStatus handles GET /api/v1/branches/{branchID}/sync/status
func (h *Handler) GetStatus(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	if branchID == "" {
		respondError(w, http.StatusBadRequest, "missing branch ID")
		return
	}

	status, err := h.service.GetStatus(r.Context(), branchID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, status)
}

// ListQueue handles GET /api/v1/branches/{branchID}/sync/queue
func (h *Handler) ListQueue(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	if branchID == "" {
		respondError(w, http.StatusBadRequest, "missing branch ID")
		return
	}

	params := QueueListParams{
		BranchID: branchID,
		Page:     1,
		PageSize: 20,
	}

	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			params.Page = v
		}
	}
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil {
			params.PageSize = v
		}
	}
	if s := r.URL.Query().Get("status"); s != "" {
		params.Status = &s
	}
	if et := r.URL.Query().Get("entity_type"); et != "" {
		params.EntityType = &et
	}

	resp, err := h.service.ListQueue(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// RetryFailed handles POST /api/v1/branches/{branchID}/sync/retry
func (h *Handler) RetryFailed(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	if branchID == "" {
		respondError(w, http.StatusBadRequest, "missing branch ID")
		return
	}

	count, err := h.service.RetryFailed(r.Context(), branchID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"retried": count,
	})
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
