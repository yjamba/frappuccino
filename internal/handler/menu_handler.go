package handler

import (
	"frappuccino/internal/service"
	"net/http"
)

type MenuHandler struct {
	menuService service.MenuService
}

func NewMenuHandler(MenuService service.MenuService) *MenuHandler {
	return &MenuHandler{menuService: MenuService}
}

func (h *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {

}
func (h *MenuHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {

}
func (h *MenuHandler) GetMenuItems(w http.ResponseWriter, r *http.Request) {

}
func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {

}
func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {

}
