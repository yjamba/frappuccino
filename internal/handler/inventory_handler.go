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
	var req struct {
		Name     string  `json:"name"`
		Unit     string  `json:"unit"`
		Quantity float64 `json:"quantity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	item, err := h.inventoryService.CreateInventoryItem(
		r.Context(),
		req.Name,
		models.UnitType(req.Unit),
		req.Quantity,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(item)
}

// GET /inventory
func (h *InventoryHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.inventoryService.GetInventoryItems(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

// GET /inventory/{id}
func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	item, err := h.inventoryService.GetInventoryItem(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if item == nil {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

// PUT /inventory/{id}
func (h *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req struct {
		Name     string  `json:"name"`
		Unit     string  `json:"unit"`
		Quantity float64 `json:"quantity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

// DELETE /inventory/{id}
func (h *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.inventoryService.DeleteInventoryItem(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *InventoryHandler) GetLeftOvers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// query params
	sortBy := r.URL.Query().Get("sortBy")
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("pageSize")

	// defaults
	page := 1
	pageSize := 10

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil {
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

	// сервис возвращает уже готовую структуру с пагинацией
	result, err := h.inventoryService.GetLeftOvers(ctx, sortBy, page, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// если Data nil — заменяем на пустой массив
	if result.Data == nil {
		result.Data = []models.LeftoverItem{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
