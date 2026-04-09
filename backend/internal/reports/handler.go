package reports

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests for reports and CSV export
type Handler struct {
	service *Service
}

// NewHandler creates a new reports handler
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

// ---------- Branch Reports ----------

// GetSalesReport handles GET /api/v1/branches/{branchID}/reports/sales
func (h *Handler) GetSalesReport(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	params := SalesReportParams{
		BranchID: branchID,
		DateFrom: r.URL.Query().Get("date_from"),
		DateTo:   r.URL.Query().Get("date_to"),
		GroupBy:  r.URL.Query().Get("group_by"),
	}

	result, err := h.service.GetSalesReport(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GetNegativeStockReport handles GET /api/v1/branches/{branchID}/reports/negative-stock
func (h *Handler) GetNegativeStockReport(w http.ResponseWriter, r *http.Request) {
	branchID := chi.URLParam(r, "branchID")

	items, err := h.service.GetNegativeStockReport(r.Context(), branchID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"items": items,
		"total": len(items),
	})
}

// ---------- HQ Reports ----------

// GetHQSalesReport handles GET /api/v1/hq/reports/sales
func (h *Handler) GetHQSalesReport(w http.ResponseWriter, r *http.Request) {
	params := SalesReportParams{
		BranchID: r.URL.Query().Get("branch_id"), // optional filter
		DateFrom: r.URL.Query().Get("date_from"),
		DateTo:   r.URL.Query().Get("date_to"),
		GroupBy:  r.URL.Query().Get("group_by"),
	}

	result, err := h.service.GetSalesReport(r.Context(), params)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GetConsolidatedReport handles GET /api/v1/hq/reports/consolidated
func (h *Handler) GetConsolidatedReport(w http.ResponseWriter, r *http.Request) {
	dateFrom := r.URL.Query().Get("date_from")
	dateTo := r.URL.Query().Get("date_to")

	result, err := h.service.GetConsolidatedReport(r.Context(), dateFrom, dateTo)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// GetHQNegativeStock handles GET /api/v1/hq/reports/negative-stock
func (h *Handler) GetHQNegativeStock(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.GetNegativeStockReport(r.Context(), "")
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"items": items,
		"total": len(items),
	})
}

// ---------- CSV Export ----------

func (h *Handler) setCSVHeaders(w http.ResponseWriter, filename string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
}

func (h *Handler) exportParams(r *http.Request) ExportParams {
	return ExportParams{
		BranchID: r.URL.Query().Get("branch_id"),
		DateFrom: r.URL.Query().Get("date_from"),
		DateTo:   r.URL.Query().Get("date_to"),
	}
}

// ExportOrders handles GET /api/v1/export/orders
func (h *Handler) ExportOrders(w http.ResponseWriter, r *http.Request) {
	h.setCSVHeaders(w, "orders.csv")
	if err := h.service.ExportOrdersCSV(r.Context(), w, h.exportParams(r)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ExportReturns handles GET /api/v1/export/returns
func (h *Handler) ExportReturns(w http.ResponseWriter, r *http.Request) {
	h.setCSVHeaders(w, "returns.csv")
	if err := h.service.ExportReturnsCSV(r.Context(), w, h.exportParams(r)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ExportInventory handles GET /api/v1/export/inventory
func (h *Handler) ExportInventory(w http.ResponseWriter, r *http.Request) {
	h.setCSVHeaders(w, "inventory.csv")
	if err := h.service.ExportInventoryCSV(r.Context(), w, h.exportParams(r)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ExportProducts handles GET /api/v1/export/products
func (h *Handler) ExportProducts(w http.ResponseWriter, r *http.Request) {
	h.setCSVHeaders(w, "products.csv")
	if err := h.service.ExportProductsCSV(r.Context(), w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ExportPromotions handles GET /api/v1/export/promotions
func (h *Handler) ExportPromotions(w http.ResponseWriter, r *http.Request) {
	h.setCSVHeaders(w, "promotions.csv")
	if err := h.service.ExportPromotionsCSV(r.Context(), w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ExportNegativeStock handles GET /api/v1/export/negative-stock
func (h *Handler) ExportNegativeStock(w http.ResponseWriter, r *http.Request) {
	h.setCSVHeaders(w, "negative-stock.csv")
	if err := h.service.ExportNegativeStockCSV(r.Context(), w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
