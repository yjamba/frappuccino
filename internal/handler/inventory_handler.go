package handler

import (
	"encoding/json"
	"frappuccino/internal/models"
	"frappuccino/internal/service"
	"frappuccino/pkg/logger"
	"net/http"
	"strconv"
)

type InventoryHandler struct {
	inventoryService service.InventoryService
}

func NewInventoryHandler(s service.InventoryService) *InventoryHandler {
	return &InventoryHandler{inventoryService: s}
}

// POST /inventory
func (h *InventoryHandler) CreateInventoryItem(w http.ResponseWriter, r *http.Request) {
	logger.Info("CreateInventoryItem called")
	var req struct {
		Name     string  `json:"name"`
		Unit     string  `json:"unit"`
		Quantity float64 `json:"quantity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode to request body", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		logger.Warn("Validation failed: name empty")
		writeErrorResponse(w, http.StatusBadRequest, "name cannot be empty")
		return
	}
	if req.Quantity < 0 {
		logger.Warn("Validation failed: negative quantity", "quantity", req.Quantity)
		writeErrorResponse(w, http.StatusBadRequest, "quantity must be >= 0")
		return
	}

	item, err := h.inventoryService.CreateInventoryItem(
		r.Context(),
		req.Name,
		models.UnitType(req.Unit),
		req.Quantity,
	)
	if err != nil {
		logger.Error("Failed to created inventory item", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}
	logger.Info("Inventory item created successfully", "ID", item.IngredientID, item.Name)
	writeJSONResponse(w, http.StatusCreated, item)
}

// GET /inventory
func (h *InventoryHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	logger.Info("GetInventoryItems called")
	items, err := h.inventoryService.GetInventoryItems(r.Context())
	if err != nil {
		logger.Error("Failed to get inventory items", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}
	logger.Debug("Inventory items", "count", len(items))
	writeJSONResponse(w, http.StatusOK, items)
}

// GET /inventory/{id}
func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	logger.Info("GetInventoryItem called", "id_raw", idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Warn("Invalid inventory id", "id_raw", idStr)
		writeErrorResponse(w, http.StatusBadRequest, "invalid id")
		return
	}

	item, err := h.inventoryService.GetInventoryItem(r.Context(), id)
	if err != nil {
		logger.Error("Failed to get inventory item", "id", id, "error", err)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}
	if item == nil {
		logger.Warn("Inventory item not found", "id", id)
		writeErrorResponse(w, http.StatusNotFound, "item not found")
		return
	}

	writeJSONResponse(w, http.StatusOK, item)
}

// PUT /inventory/{id}
func (h *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	logger.Info("UpdatedInventoryItem called", "id", idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Warn("Invalid inventory id", "id", idStr)
		writeErrorResponse(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req struct {
		Name     string  `json:"name"`
		Unit     string  `json:"unit"`
		Quantity float64 `json:"quantity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Warn("Invalid request body", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	item, err := h.inventoryService.UpdateInventoryItem(
		r.Context(),
		id,
		req.Name,
		models.UnitType(req.Unit),
		req.Quantity,
	)
	if err != nil {
		logger.Warn("Invalid inventory id", "id", idStr)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSONResponse(w, http.StatusOK, item)
}

// DELETE /inventory/{id}
func (h *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	logger.Info("DeleteInventoryItem called", "id_raw", idStr)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Warn("Invalid inventory id", "id_raw", idStr)
		writeErrorResponse(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.inventoryService.DeleteInventoryItem(r.Context(), id); err != nil {
		logger.Error("Failed to delete inventory item", "id", id, "error", err)
		writeErrorResponse(w, http.StatusNotFound, err.Error())
		return
	}
	logger.Info("Inventory item deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

// GET /inventory/leftovers
func (h *InventoryHandler) GetLeftOvers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sortBy := r.URL.Query().Get("sortBy")
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("pageSize")
	logger.Info("GetLeftOvers called", "sortBy", sortBy, "pageStr", pageStr, "pageSizeStr", pageSizeStr)

	page := 1
	pageSize := 10

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil {
			logger.Error("Failed to get leftovers", "error", err)
			writeErrorResponse(w, http.StatusBadRequest, "Invalid page number")
			return
		}
		if p < 1 {
			writeErrorResponse(w, http.StatusBadRequest, "Page cannot be less than 1")
			return
		}
		page = p
	}

	if pageSizeStr != "" {
		ps, err := strconv.Atoi(pageSizeStr)
		if err != nil {
			writeErrorResponse(w, http.StatusBadRequest, "Invalid page size")
			return
		}
		if ps < 1 {
			writeErrorResponse(w, http.StatusBadRequest, "Page size cannot be less than 1")
			return
		}
		if ps > 100 {
			writeErrorResponse(w, http.StatusBadRequest, "Page size cannot be over 100")
			return
		}
		pageSize = ps
	}

	logger.Debug("[GetLeftOvers] query params: sortBy=%s page=%d pageSize=%d", sortBy, page, pageSize)

	result, err := h.inventoryService.GetLeftOvers(ctx, sortBy, page, pageSize)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	if result.Data == nil {
		result.Data = []models.LeftoverItem{}
	}

	writeJSONResponse(w, http.StatusOK, result)
}
