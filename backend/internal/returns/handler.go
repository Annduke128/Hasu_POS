package returns

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for returns
type Handler struct {
	service *Service
}

// NewHandler creates a new returns handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

// CreateReturn handles POST /api/v1/branches/{branchID}/returns
func (h *Handler) CreateReturn(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	accountID, ok := r.Context().Value("account_id").(string)
	if !ok || accountID == "" {
		respondError(w, http.StatusUnauthorized, "missing account context")
		return
	}

	var req CreateReturnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ret, err := h.service.CreateReturn(r.Context(), branchID, accountID, req)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, ret)
}

// GetReturn handles GET /api/v1/branches/{branchID}/returns/{returnID}
func (h *Handler) GetReturn(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	returnID := chi.URLParam(r, "returnID")

	ret, err := h.service.GetReturn(r.Context(), returnID, branchID)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, ret)
}

// ListReturns handles GET /api/v1/branches/{branchID}/returns
func (h *Handler) ListReturns(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	params := ReturnListParams{
		BranchID: branchID,
		OrderID:  r.URL.Query().Get("order_id"),
		DateFrom: r.URL.Query().Get("date_from"),
		DateTo:   r.URL.Query().Get("date_to"),
		Search:   r.URL.Query().Get("search"),
		Page:     page,
		PageSize: pageSize,
	}

	result, err := h.service.ListReturns(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}
