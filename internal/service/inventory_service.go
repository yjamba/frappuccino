package service

import (
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/internal/models"
)

type InventoryService interface {
	CreateInventoryItem(name, unit string, quantity float64) (*models.InventoryItem, error) // определение контракта, публичное api сервиса
	UpdateInventoryItem(id int, name, unit string, quantity float64) (*models.InventoryItem, error)
	GetInventoryItem(id int) (*models.InventoryItem, error)
	GetInventoryItems() ([]*models.InventoryItem, error)
	DeleteInventoryItem(id int) error
}

type inventoryService struct {
	inventoryRepo dal.InventoryRepository
	//menuService   MenuService
	//orderService  OrderService
}

func NewInventoryService(inventoryRepo dal.InventoryRepository) InventoryService {
	return &inventoryService{inventoryRepo: inventoryRepo}
}

func (h *inventoryService) CreateInventoryItem(name, unit string, quantity float64) (*models.InventoryItem, error) {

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
		Name:     name,
		Unit:     unit,
		Quantity: quantity,
	}
	if err := h.inventoryRepo.CreateInventoryItem(inventoryItem); err != nil {
		return nil, fmt.Errorf("failed to created")
	}
	return inventoryItem, nil // передаю в dal name,unit,quantity
}

func (h *inventoryService) UpdateInventoryItem(id int, name, unit string, quantity float64) (*models.InventoryItem, error) {
	return nil, nil
}
func (h *inventoryService) GetInventoryItem(id int) (*models.InventoryItem, error) {
	return nil, nil
}

func (h *inventoryService) GetInventoryItems() ([]*models.InventoryItem, error) {
	return nil, nil
}

func (h *inventoryService) DeleteInventoryItem(id int) error {
	return nil
}
