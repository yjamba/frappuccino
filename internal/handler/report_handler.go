package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"frappuccino/internal/service"
	"frappuccino/pkg/logger"
)

type ReportHandler struct {
	reportService service.ReportService
	searchService service.SearchService
}

// NewReportHandler creates a new report handler
func NewReportHandler(reportService service.ReportService, searchService service.SearchService) *ReportHandler {
	return &ReportHandler{
		reportService: reportService,
		searchService: searchService,
	}
}

// GetTotalSales handles GET /reports/total-sales
func (h *ReportHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	response, err := h.reportService.GetTotalSales(ctx)
	if err != nil {
		logger.Error("Failed to get total sales", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Failed to retrieve total sales")
		return
	}

	writeJSONResponse(w, http.StatusOK, response)
	logger.Info("Total sales retrieved successfully", "total_sales", response.TotalSales)
}

// GetPopularItems handles GET /reports/popular-items
func (h *ReportHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	response, err := h.reportService.GetPopularItems(ctx)
	if err != nil {
		logger.Error("Failed to get popular items", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Failed to retrieve popular items")
		return
	}

	writeJSONResponse(w, http.StatusOK, response)
	logger.Info("Popular items retrieved successfully", "count", len(*response))
}

// GetOrderedItemsByPeriod handles GET /reports/orderedItemsByPeriod
func (h *ReportHandler) GetOrderedItemsByPeriod(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Parse query parameters
	period := r.URL.Query().Get("period")
	month := r.URL.Query().Get("month")
	year := r.URL.Query().Get("year")

	// Validate required parameters
	if period == "" {
		writeErrorResponse(w, http.StatusBadRequest, "period parameter is required")
		return
	}

	response, err := h.reportService.GetOrderedItemsByPeriod(ctx, period, month, year)
	if err != nil {
		logger.Error("Failed to get ordered items by period", "error", err, "period", period, "month", month, "year", year)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSONResponse(w, http.StatusOK, response)
	logger.Info("Ordered items by period retrieved successfully", "period", period, "month", month, "year", year)
}

// SearchFullText handles GET /reports/search
func (h *ReportHandler) SearchFullText(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Parse query parameters
	query := r.URL.Query().Get("q")
	filter := r.URL.Query().Get("filter")
	minPriceStr := r.URL.Query().Get("minPrice")
	maxPriceStr := r.URL.Query().Get("maxPrice")

	// Validate required parameters
	if query == "" {
		writeErrorResponse(w, http.StatusBadRequest, "q parameter is required")
		return
	}

	// Parse price parameters
	var minPrice, maxPrice *float64
	var err error

	if minPriceStr != "" {
		minPriceVal, err := strconv.ParseFloat(minPriceStr, 64)
		if err != nil {
			writeErrorResponse(w, http.StatusBadRequest, "Invalid minPrice parameter")
			return
		}
		minPrice = &minPriceVal
	}

	if maxPriceStr != "" {
		maxPriceVal, err := strconv.ParseFloat(maxPriceStr, 64)
		if err != nil {
			writeErrorResponse(w, http.StatusBadRequest, "Invalid maxPrice parameter")
			return
		}
		maxPrice = &maxPriceVal
	}

	// Perform search
	result, err := h.searchService.SearchFullText(ctx, query, filter, minPrice, maxPrice)
	if err != nil {
		logger.Error("Failed to perform search", "error", err, "query", query, "filter", filter)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSONResponse(w, http.StatusOK, result)
	logger.Info("Search completed successfully", "query", query, "filter", filter, "total_matches", result.TotalMatches)
}
