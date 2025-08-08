package handler

import (
	"frappuccino/internal/service"
	"net/http"
)

type InventoryHandler struct {
	inventoryService service.InventoryService //
}

func NewInventoryHandler(InventoryService service.InventoryService) *InventoryHandler {
	return &InventoryHandler{inventoryService: InventoryService}
}

func (h *InventoryHandler) CreateInventoryItem(w http.ResponseWriter, r *http.Request) {

}

func (h *InventoryHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {

}

func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {

}

func (h *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {

}

func (h *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {

}
