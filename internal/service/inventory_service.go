package service

import (
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/internal/models"
)

type InventoryService interface {
	CreateInventoryItem(ingredientId, name, unit string, quantity float64) (*models.InventoryItem, error) // определение контракта, публичное api сервиса
	UpdateInventoryItem(id, name, unit string, quantity float64) (*models.InventoryItem, error)
	GetInventoryItem(id string) (*models.InventoryItem, error)
	GetInventoryItems() ([]*models.InventoryItem, error)
	DeleteInventoryItem(id string) error
}

type inventoryService struct {
	inventoryRepo dal.InventoryRepository
	//menuService   MenuService
	//orderService  OrderService
}

func NewInventoryService(inventoryRepo dal.InventoryRepository) InventoryService {
	return &inventoryService{inventoryRepo: inventoryRepo}
}

func (h *inventoryService) CreateInventoryItem(ingredientId, name, unit string, quantity float64) (*models.InventoryItem, error) {
	//необходимые вещи при
	if name == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}
	if unit == "" {
		return nil, fmt.Errorf("unit cannot be empty")
	}
	if quantity < 0 {
		return nil, fmt.Errorf("quantity must be greater then or equal to 0")
	}
	inventoryItem := &models.InventoryItem{
		ID:       id,
		Name:     name,
		Unit:     unit,
		Quantity: quantity,
	}
	if err := h.inventoryRepo.CreateInventoryItem(inventoryItem); err != nil {
		return nil, fmt.Errorf("failed to created")
	}
}

func (h *inventoryService) UpdateInventoryItem(id, name, unit string, quantity float64) (*models.InventoryItem, error) {
	return nil, nil
}
func (h *inventoryService) GetInventoryItem(id string) (*models.InventoryItem, error) {
	return nil, nil
}

func (h *inventoryService) GetInventoryItems() ([]*models.InventoryItem, error) {
	return nil, nil
}

func (h *inventoryService) DeleteInventoryItem(id string) error {
	return nil
}
