package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/annduke/hasu-pos/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for catalog operations
type Handler struct {
	service *Service
}

// NewHandler creates a new catalog handler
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

// ListProducts handles GET /api/v1/branches/{branchID}/products
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	params := ProductListParams{
		BranchID: branchID,
		Search:   r.URL.Query().Get("search"),
		Category: r.URL.Query().Get("category"),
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
	if active := r.URL.Query().Get("active"); active != "" {
		b := active == "true"
		params.Active = &b
	}

	result, err := h.service.ListProducts(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list products")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GetProduct handles GET /api/v1/branches/{branchID}/products/{productID}
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	productID := chi.URLParam(r, "productID")

	product, err := h.service.GetProductWithPrice(r.Context(), productID, branchID)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get product")
		return
	}

	respondJSON(w, http.StatusOK, product)
}

// CreateProduct handles POST /api/v1/branches/{branchID}/products
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	role := middleware.GetRoleFromContext(r)

	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Validate required fields
	if req.SKU == "" || req.Name == "" {
		respondError(w, http.StatusBadRequest, "sku and name are required")
		return
	}

	// Branch users can only create local products for their branch
	if role != middleware.RoleHQAdmin {
		req.OwnerType = "local"
		req.OwnerBranchID = &branchID
	}

	// HQ admin can create either hq or local products
	if req.OwnerType == "" {
		req.OwnerType = "hq"
	}

	product, err := h.service.CreateProduct(r.Context(), req)
	if err != nil {
		if errors.Is(err, ErrDuplicateSKU) {
			respondError(w, http.StatusConflict, "SKU already exists")
			return
		}
		if errors.Is(err, ErrInvalidVATRate) {
			respondError(w, http.StatusBadRequest, "VAT rate must be 8 or 10")
			return
		}
		if errors.Is(err, ErrInvalidOwnerType) {
			respondError(w, http.StatusBadRequest, "owner_type must be 'hq' or 'local'")
			return
		}
		if errors.Is(err, ErrMissingBranchID) {
			respondError(w, http.StatusBadRequest, "owner_branch_id required for local products")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create product")
		return
	}

	respondJSON(w, http.StatusCreated, product)
}

// UpdateProduct handles PUT /api/v1/branches/{branchID}/products/{productID}
func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productID")

	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	product, err := h.service.UpdateProduct(r.Context(), productID, req)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		if errors.Is(err, ErrDuplicateSKU) {
			respondError(w, http.StatusConflict, "SKU already exists")
			return
		}
		if errors.Is(err, ErrInvalidVATRate) {
			respondError(w, http.StatusBadRequest, "VAT rate must be 8 or 10")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update product")
		return
	}

	respondJSON(w, http.StatusOK, product)
}

// DeleteProduct handles DELETE /api/v1/branches/{branchID}/products/{productID}
func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "productID")

	err := h.service.DeleteProduct(r.Context(), productID)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete product")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "product deactivated"})
}

// SetBranchPrice handles PUT /api/v1/branches/{branchID}/products/{productID}/price
func (h *Handler) SetBranchPrice(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	productID := chi.URLParam(r, "productID")

	var req SetBranchPriceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Price < 0 {
		respondError(w, http.StatusBadRequest, "price must be non-negative")
		return
	}

	bp, err := h.service.SetBranchPrice(r.Context(), productID, branchID, req.Price)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to set branch price")
		return
	}

	respondJSON(w, http.StatusOK, bp)
}

// GetBranchPrice handles GET /api/v1/branches/{branchID}/products/{productID}/price
func (h *Handler) GetBranchPrice(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	productID := chi.URLParam(r, "productID")

	bp, err := h.service.GetBranchPrice(r.Context(), productID, branchID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get branch price")
		return
	}

	if bp == nil {
		// No override — return the base price info
		product, err := h.service.GetProduct(r.Context(), productID)
		if err != nil {
			if errors.Is(err, ErrProductNotFound) {
				respondError(w, http.StatusNotFound, "product not found")
				return
			}
			respondError(w, http.StatusInternalServerError, "failed to get product")
			return
		}
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"product_id": productID,
			"branch_id":  branchID,
			"price":      product.BasePrice,
			"is_override": false,
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"product_id":  bp.ProductID,
		"branch_id":   bp.BranchID,
		"price":       bp.Price,
		"is_override": true,
	})
}

// DeleteBranchPrice handles DELETE /api/v1/branches/{branchID}/products/{productID}/price
func (h *Handler) DeleteBranchPrice(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	productID := chi.URLParam(r, "productID")

	err := h.service.DeleteBranchPrice(r.Context(), productID, branchID)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "no branch price override found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete branch price")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "branch price override removed"})
}

// LookupByBarcode handles GET /api/v1/branches/{branchID}/products/barcode/{barcode}
func (h *Handler) LookupByBarcode(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")
	barcode := chi.URLParam(r, "barcode")

	product, err := h.service.LookupByBarcode(r.Context(), barcode, branchID)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			respondError(w, http.StatusNotFound, "product not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to lookup product")
		return
	}

	respondJSON(w, http.StatusOK, product)
}

// HQListProducts handles GET /api/v1/hq/products (all products for HQ view)
func (h *Handler) HQListProducts(w http.ResponseWriter, r *http.Request) {
	params := ProductListParams{
		Search:   r.URL.Query().Get("search"),
		Category: r.URL.Query().Get("category"),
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
	if active := r.URL.Query().Get("active"); active != "" {
		b := active == "true"
		params.Active = &b
	}

	result, err := h.service.ListProducts(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list products")
		return
	}

	respondJSON(w, http.StatusOK, result)
}
