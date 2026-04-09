package inventory

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/annduke/hasu-pos/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for inventory operations
type Handler struct {
	service *Service
}

// NewHandler creates a new inventory handler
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

// GetStock handles GET /api/v1/branches/{branchID}/inventory/{productID}
func (h *Handler) GetStock(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	productID := chi.URLParam(r, "productID")

	inv, err := h.service.GetStock(r.Context(), productID, branchID)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get stock")
		return
	}

	respondJSON(w, http.StatusOK, inv)
}

// AdjustStock handles POST /api/v1/branches/{branchID}/inventory/{productID}/adjust
func (h *Handler) AdjustStock(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	productID := chi.URLParam(r, "productID")

	var req AdjustStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Reason == "" {
		respondError(w, http.StatusBadRequest, "reason is required")
		return
	}

	accountID := middleware.GetAccountIDFromContext(r)
	inv, err := h.service.AdjustStock(r.Context(), productID, branchID, accountID, req)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to adjust stock")
		return
	}

	respondJSON(w, http.StatusOK, inv)
}

// ImportStock handles POST /api/v1/branches/{branchID}/inventory/import
func (h *Handler) ImportStock(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	var req ImportStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.Items) == 0 {
		respondError(w, http.StatusBadRequest, "items required")
		return
	}

	accountID := middleware.GetAccountIDFromContext(r)
	items, err := h.service.ImportStock(r.Context(), branchID, accountID, req)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to import stock")
		return
	}

	respondJSON(w, http.StatusCreated, items)
}

// ListInventory handles GET /api/v1/branches/{branchID}/inventory
func (h *Handler) ListInventory(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	params := InventoryListParams{
		BranchID:     branchID,
		NegativeOnly: r.URL.Query().Get("negative_only") == "true",
		Search:       r.URL.Query().Get("search"),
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

	result, err := h.service.ListInventory(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list inventory")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GetAdjustments handles GET /api/v1/branches/{branchID}/inventory/{productID}/adjustments
func (h *Handler) GetAdjustments(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	productID := chi.URLParam(r, "productID")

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

	result, err := h.service.GetAdjustments(r.Context(), productID, branchID, page, pageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get adjustments")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GetNegativeStock handles GET /api/v1/branches/{branchID}/inventory/negative
func (h *Handler) GetNegativeStock(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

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

	result, err := h.service.GetNegativeStock(r.Context(), branchID, page, pageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get negative stock")
		return
	}

	respondJSON(w, http.StatusOK, result)
}
