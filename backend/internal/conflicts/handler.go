package conflicts

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/annduke/hasu-pos/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for SKU conflicts
type Handler struct {
	service *Service
}

// NewHandler creates a new conflicts handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// CreateOverride handles POST /api/v1/branches/{branchID}/conflicts/override
func (h *Handler) CreateOverride(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	accountID := middleware.GetAccountIDFromContext(r)

	var req CreateOverrideRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ProductID == "" {
		respondError(w, http.StatusBadRequest, "product_id is required")
		return
	}
	if len(req.OverrideData) == 0 {
		respondError(w, http.StatusBadRequest, "override_data is required")
		return
	}

	conflict, err := h.service.CreateOverride(r.Context(), branchID, accountID, req)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		if errors.Is(err, ErrNotHQProduct) {
			respondError(w, http.StatusBadRequest, "product is not HQ-owned")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create override conflict")
		return
	}

	respondJSON(w, http.StatusCreated, conflict)
}

// SubmitLocalSKU handles POST /api/v1/branches/{branchID}/conflicts/submit-local
func (h *Handler) SubmitLocalSKU(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	accountID := middleware.GetAccountIDFromContext(r)

	var req SubmitLocalSKURequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ProductID == "" {
		respondError(w, http.StatusBadRequest, "product_id is required")
		return
	}

	conflict, err := h.service.SubmitLocalSKU(r.Context(), branchID, accountID, req)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		if errors.Is(err, ErrNotLocalProduct) {
			respondError(w, http.StatusBadRequest, "product is not local")
			return
		}
		if errors.Is(err, ErrBranchMismatch) {
			respondError(w, http.StatusForbidden, "product does not belong to branch")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to submit local SKU conflict")
		return
	}

	respondJSON(w, http.StatusCreated, conflict)
}

// ResolveConflict handles POST /api/v1/conflicts/{conflictID}/resolve
func (h *Handler) ResolveConflict(w http.ResponseWriter, r *http.Request) {
	conflictID := chi.URLParam(r, "conflictID")
	accountID := middleware.GetAccountIDFromContext(r)

	var req ResolveConflictRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Action != "approve" && req.Action != "reject" && req.Action != "force" {
		respondError(w, http.StatusBadRequest, "invalid action")
		return
	}

	conflict, err := h.service.ResolveConflict(r.Context(), conflictID, accountID, req)
	if err != nil {
		if errors.Is(err, ErrConflictNotFound) {
			respondError(w, http.StatusNotFound, "conflict not found")
			return
		}
		if errors.Is(err, ErrAlreadyResolved) {
			respondError(w, http.StatusBadRequest, "conflict already resolved")
			return
		}
		if errors.Is(err, ErrInvalidAction) {
			respondError(w, http.StatusBadRequest, "invalid action")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to resolve conflict")
		return
	}

	respondJSON(w, http.StatusOK, conflict)
}

// GetConflict handles GET /api/v1/conflicts/{conflictID}
func (h *Handler) GetConflict(w http.ResponseWriter, r *http.Request) {
	conflictID := chi.URLParam(r, "conflictID")

	conflict, err := h.service.GetConflict(r.Context(), conflictID)
	if err != nil {
		if errors.Is(err, ErrConflictNotFound) {
			respondError(w, http.StatusNotFound, "conflict not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get conflict")
		return
	}

	respondJSON(w, http.StatusOK, conflict)
}

// ListConflicts handles GET /api/v1/branches/{branchID}/conflicts
func (h *Handler) ListConflicts(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	params := ConflictListParams{
		BranchID:     branchID,
		Status:       r.URL.Query().Get("status"),
		ConflictType: r.URL.Query().Get("conflict_type"),
		Page:         1,
		PageSize:     20,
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

	result, err := h.service.ListConflicts(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list conflicts")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// ListPendingConflicts handles GET /api/v1/conflicts/pending
func (h *Handler) ListPendingConflicts(w http.ResponseWriter, r *http.Request) {
	page := 1
	pageSize := 20

	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			page = v
		}
	}
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil {
			pageSize = v
		}
	}

	result, err := h.service.ListPendingConflicts(r.Context(), page, pageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list pending conflicts")
		return
	}

	respondJSON(w, http.StatusOK, result)
}
