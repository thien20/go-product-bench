package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/thien/go-product-bench/internal/product"
)

type Handler struct {
	service *product.Service
}

type searchResponse struct {
	Source   string            `json:"source"`
	Count    int               `json:"count"`
	Products []product.Product `json:"products,omitempty"`
}

func NewHandler(service *product.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.handleHealth)
	mux.HandleFunc("/products/search", h.handleRawSearch)
	mux.HandleFunc("/products/search/cached", h.handleCachedSearch)
	return mux
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleRawSearch(w http.ResponseWriter, r *http.Request) {
	category, limit, includeProducts, ok := parseSearchInputs(w, r)
	if !ok {
		return
	}

	start := time.Now()
	products, err := h.service.SearchRaw(r.Context(), category, limit)
	searchDuration := time.Since(start)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Server-Timing", formatServerTiming("search", searchDuration))
	writeJSON(w, http.StatusOK, searchResponse{
		Source:   "db",
		Count:    len(products),
		Products: maybeProducts(includeProducts, products),
	})
}

func (h *Handler) handleCachedSearch(w http.ResponseWriter, r *http.Request) {
	category, limit, includeProducts, ok := parseSearchInputs(w, r)
	if !ok {
		return
	}

	start := time.Now()
	result, source, err := h.service.SearchCached(r.Context(), category, limit, includeProducts)
	searchDuration := time.Since(start)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Server-Timing", formatServerTiming(source, searchDuration))
	writeJSON(w, http.StatusOK, searchResponse{
		Source:   source,
		Count:    result.Count,
		Products: result.Products,
	})
}

func parseSearchInputs(w http.ResponseWriter, r *http.Request) (string, int, bool, bool) {
	category := r.URL.Query().Get("category")
	if category == "" {
		category = "electronics"
	}

	limit := 20
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 || parsed > 1000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "limit must be between 1 and 1000"})
			return "", 0, false, false
		}
		limit = parsed
	}

	includeProducts := true
	if rawIncludeProducts := r.URL.Query().Get("include_products"); rawIncludeProducts != "" {
		parsed, err := strconv.ParseBool(rawIncludeProducts)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "include_products must be a boolean"})
			return "", 0, false, false
		}
		includeProducts = parsed
	}

	return category, limit, includeProducts, true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func maybeProducts(includeProducts bool, products []product.Product) []product.Product {
	if includeProducts {
		return products
	}
	return nil
}

func formatServerTiming(name string, duration time.Duration) string {
	return name + ";dur=" + strconv.FormatFloat(float64(duration.Microseconds())/1000, 'f', 3, 64)
}
