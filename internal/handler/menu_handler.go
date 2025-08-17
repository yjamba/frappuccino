package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"frappuccino/internal/models"
	"frappuccino/internal/service"
	"frappuccino/pkg/logger"
)

type MenuHandler struct {
	menuService service.MenuService
}

func NewMenuHandler(menuService service.MenuService) *MenuHandler {
	return &MenuHandler{menuService: menuService}
}

// POST /menu
func (h *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string              `json:"name"`
		Description string              `json:"description"`
		Category    models.MenuCategory `json:"category"`
		Price       float64             `json:"price"`
		Available   bool                `json:"available"`
		Attributes  map[string]any      `json:"attributes"`
		Tags        []string            `json:"tags"`
	}
	logger.Info("CreateMenuItem called")

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode menu item JSON", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Basic validation
	if req.Name == "" {
		logger.Warn("Validation failed: name empty")
		writeErrorResponse(w, http.StatusBadRequest, "Menu item name is required")
		return
	}
	if req.Price < 0 {
		logger.Warn("Negative price", "price", req.Price)
		writeErrorResponse(w, http.StatusBadRequest, "Price cannot be negative")
		return
	}

	item, err := h.menuService.CreateMenuItem(
		r.Context(),
		req.Name,
		req.Description,
		req.Category,
		req.Price,
		req.Available,
		req.Attributes,
		req.Tags,
	)
	if err != nil {
		logger.Error("Failed to create menu item", "error", err)
		if isBusinessLogicError(err) {
			writeErrorResponse(w, http.StatusBadRequest, err.Error())
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to create menu item")
		}
		return
	}

	writeJSONResponse(w, http.StatusCreated, item)
	logger.Info("Menu item created successfully", "item_id", item.ID)
}

// GET /menu/{id}
func (h *MenuHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	logger.Info("GetMenuItem called")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		logger.Error("Invalid menu item ID", "id", idStr, "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid menu item ID")
		return
	}

	item, err := h.menuService.GetMenuItem(r.Context(), id)
	if err != nil {
		logger.Error("Failed to get menu item", "item_id", id, "error", err)
		if isNotFoundError(err) {
			writeErrorResponse(w, http.StatusNotFound, "Menu item not found")
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve menu item")
		}
		return
	}
	if item == nil {
		writeErrorResponse(w, http.StatusNotFound, "Menu item not found")
		return
	}

	writeJSONResponse(w, http.StatusOK, item)
}

// GET /menu
func (h *MenuHandler) GetMenuItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.menuService.GetMenuItems(r.Context())
	if err != nil {
		logger.Error("Failed to get menu items", "error", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to retrieve menu items")
		return
	}

	writeJSONResponse(w, http.StatusOK, items)
}

// PUT /menu/{id}
func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	logger.Info("UpdateMenuItem called")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		logger.Error("Invalid menu item ID", "id", idStr, "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid menu item ID")
		return
	}

	var req struct {
		Name        string              `json:"name"`
		Description string              `json:"description"`
		Category    models.MenuCategory `json:"category"`
		Price       float64             `json:"price"`
		Available   bool                `json:"available"`
		Attributes  map[string]any      `json:"attributes"`
		Tags        []string            `json:"tags"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode menu item JSON", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if req.Name == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Menu item name is required")
		return
	}
	if req.Price < 0 {
		writeErrorResponse(w, http.StatusBadRequest, "Price cannot be negative")
		return
	}

	item, err := h.menuService.UpdateMenuItem(
		r.Context(),
		id,
		req.Name,
		req.Description,
		req.Category,
		req.Price,
		req.Available,
		req.Attributes,
		req.Tags,
	)
	if err != nil {
		logger.Error("Failed to update menu item", "item_id", id, "error", err)
		if isNotFoundError(err) {
			writeErrorResponse(w, http.StatusNotFound, "Menu item not found")
		} else if isBusinessLogicError(err) {
			writeErrorResponse(w, http.StatusBadRequest, err.Error())
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to update menu item")
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, item)
	logger.Info("Menu item updated successfully", "item_id", id)
}

// DELETE /menu/{id}
func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	logger.Info("DeleteMenuItem called")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		logger.Error("Invalid menu item ID", "id", idStr, "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid menu item ID")
		return
	}

	if err := h.menuService.DeleteMenuItem(r.Context(), id); err != nil {
		logger.Error("Failed to delete menu item", "item_id", id, "error", err)
		if isNotFoundError(err) {
			writeErrorResponse(w, http.StatusNotFound, "Menu item not found")
		} else if isBusinessLogicError(err) {
			writeErrorResponse(w, http.StatusBadRequest, err.Error())
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete menu item")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
	logger.Info("Menu item deleted successfully", "item_id", id)
}
