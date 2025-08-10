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

	if name == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}
	if unit == "" {
		return nil, fmt.Errorf("unit cannot be empty")
	}
	if quantity < 0 {
		return nil, fmt.Errorf("quantity must be greater then or equal to 0")
	}
	existingItem, err := h.inventoryRepo.GetInventoryItem(id)
	if err != nil {
		return nil, fmt.Errorf("failed to check item existence: %w", err)
	}
	if existingItem == nil {
		return nil, fmt.Errorf("item with id %d not found", id)
	}
	inventoryItem := &models.InventoryItem{
		ID:       id,
		Name:     name,
		Unit:     unit,
		Quantity: quantity,
	}
	if err := h.inventoryRepo.UpdateInventoryItem(inventoryItem); err != nil {
		return nil, fmt.Errorf("failed to updated")
	}
	return inventoryItem, nil
}
func (h *inventoryService) GetInventoryItem(id int) (*models.InventoryItem, error) {
	if id <= 0 {
		return nil, fmt.Errorf("id empty")
	}

	item, err := h.inventoryRepo.GetInventoryItem(id) //dal inventory
	if err != nil {
		return nil, fmt.Errorf("failed to get")
	}
	if item == nil {
		return nil, fmt.Errorf("inventory item with id %d not found", id)
	}
	return item, nil
}

func (h *inventoryService) GetInventoryItems() ([]*models.InventoryItem, error) {
	items, err := h.inventoryRepo.GetInventoryItems()
	if err != nil {
		return nil, fmt.Errorf("failed to get %w", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("inventory items not found")
	}
	return items, nil
}

func (h *inventoryService) DeleteInventoryItem(id int) error {
	if id <= 0 {
		return fmt.Errorf("id empty")
	}
	if err := h.inventoryRepo.DeleteInventoryItem(id); err != nil {
		return fmt.Errorf("inventory item not found %w", err)
	}

	return nil
}
