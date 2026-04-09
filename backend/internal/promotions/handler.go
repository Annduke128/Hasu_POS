package promotions

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/annduke/hasu-pos/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for promotions
type Handler struct {
	service *Service
}

// NewHandler creates a new promotions handler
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

// CreatePromotion handles POST /api/v1/promotions
func (h *Handler) CreatePromotion(w http.ResponseWriter, r *http.Request) {
	var req CreatePromotionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	accountID := middleware.GetAccountIDFromContext(r)
	promotion, err := h.service.CreatePromotion(r.Context(), accountID, req)
	if err != nil {
		if errors.Is(err, ErrDuplicateCode) {
			respondError(w, http.StatusConflict, "promotion code already exists")
			return
		}
		if errors.Is(err, ErrInvalidPromoType) || errors.Is(err, ErrInvalidScope) || errors.Is(err, ErrInvalidDiscountType) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create promotion")
		return
	}

	respondJSON(w, http.StatusCreated, promotion)
}

// GetPromotion handles GET /api/v1/promotions/{promotionID}
func (h *Handler) GetPromotion(w http.ResponseWriter, r *http.Request) {
	promotionID := chi.URLParam(r, "promotionID")

	promotion, err := h.service.GetPromotion(r.Context(), promotionID)
	if err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			respondError(w, http.StatusNotFound, "promotion not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to get promotion")
		return
	}

	respondJSON(w, http.StatusOK, promotion)
}

// UpdatePromotion handles PUT /api/v1/promotions/{promotionID}
func (h *Handler) UpdatePromotion(w http.ResponseWriter, r *http.Request) {
	promotionID := chi.URLParam(r, "promotionID")

	var req UpdatePromotionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	promotion, err := h.service.UpdatePromotion(r.Context(), promotionID, req)
	if err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			respondError(w, http.StatusNotFound, "promotion not found")
			return
		}
		if errors.Is(err, ErrInvalidDiscountType) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to update promotion")
		return
	}

	respondJSON(w, http.StatusOK, promotion)
}

// TogglePromotion handles PATCH /api/v1/promotions/{promotionID}/toggle
func (h *Handler) TogglePromotion(w http.ResponseWriter, r *http.Request) {
	promotionID := chi.URLParam(r, "promotionID")

	var req ToggleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	promotion, err := h.service.TogglePromotion(r.Context(), promotionID, req.IsActive)
	if err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			respondError(w, http.StatusNotFound, "promotion not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to toggle promotion")
		return
	}

	respondJSON(w, http.StatusOK, promotion)
}

// DeletePromotion handles DELETE /api/v1/promotions/{promotionID}
func (h *Handler) DeletePromotion(w http.ResponseWriter, r *http.Request) {
	promotionID := chi.URLParam(r, "promotionID")

	if err := h.service.DeletePromotion(r.Context(), promotionID); err != nil {
		if errors.Is(err, ErrPromotionNotFound) {
			respondError(w, http.StatusNotFound, "promotion not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to delete promotion")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "promotion deleted"})
}

// ListPromotions handles GET /api/v1/branches/{branchID}/promotions
func (h *Handler) ListPromotions(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	params := PromotionListParams{
		BranchID:  branchID,
		PromoType: r.URL.Query().Get("promo_type"),
		Scope:     r.URL.Query().Get("scope"),
		Page:      1,
		PageSize:  20,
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

	result, err := h.service.ListPromotions(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list promotions")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// CalculatePromotions handles POST /api/v1/promotions/calculate
func (h *Handler) CalculatePromotions(w http.ResponseWriter, r *http.Request) {
	var req CalculatePromosRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.service.CalculatePromotions(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to calculate promotions")
		return
	}

	respondJSON(w, http.StatusOK, result)
}
