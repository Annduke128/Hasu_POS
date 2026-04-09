package einvoice

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for e-invoice previews
type Handler struct {
	service *Service
}

// NewHandler creates a new einvoice handler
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

// CreatePreview handles POST /api/v1/branches/{branchID}/einvoice
func (h *Handler) CreatePreview(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	accountID, ok := r.Context().Value("account_id").(string)
	if !ok || accountID == "" {
		respondError(w, http.StatusUnauthorized, "missing account context")
		return
	}

	var req CreatePreviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	preview, err := h.service.CreatePreview(r.Context(), branchID, accountID, req)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, preview)
}

// GetPreview handles GET /api/v1/branches/{branchID}/einvoice/{previewID}
func (h *Handler) GetPreview(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	previewID := chi.URLParam(r, "previewID")

	preview, err := h.service.GetPreview(r.Context(), previewID, branchID)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, preview)
}

// MarkPreviewed handles PATCH /api/v1/branches/{branchID}/einvoice/{previewID}/preview
func (h *Handler) MarkPreviewed(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	previewID := chi.URLParam(r, "previewID")

	preview, err := h.service.MarkPreviewed(r.Context(), previewID, branchID)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, preview)
}

// ListPreviews handles GET /api/v1/branches/{branchID}/einvoice
func (h *Handler) ListPreviews(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	params := PreviewListParams{
		BranchID: branchID,
		OrderID:  r.URL.Query().Get("order_id"),
		Status:   r.URL.Query().Get("status"),
		Page:     page,
		PageSize: pageSize,
	}

	result, err := h.service.ListPreviews(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}
