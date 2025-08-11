package service

import (
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/internal/models"
)

type MenuService interface {
	CreateMenuItem(name, description, category string, price float64, isAvailable bool, customization map[string]any, allergens []string) (*models.MenuItem, error)
	GetMenuItems() ([]*models.MenuItem, error)
	GetMenuItem(id int64) (*models.MenuItem, error)
	UpdateMenuItem(id int64, name, description, category string, price float64, isAvailable bool, customization map[string]any, allergens []string) (*models.MenuItem, error)
	DeleteMenuItem(id int64) error
}

type menuService struct {
	menuRepo dal.MenuRepository
}

func NewMenuService(menuRepo dal.MenuRepository) MenuService {
	return &menuService{menuRepo: menuRepo}
}
func (h *menuService) CreateMenuItem(name, description, category string, price float64, isAvailable bool, customization map[string]any, allergens []string) (*models.MenuItem, error) {
	if name == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}
	if description == "" {
		return nil, fmt.Errorf("description cannot be empty")
	}
	if category == "" {
		return nil, fmt.Errorf("category cannot be empty")
	}
	if price < 0 {
		return nil, fmt.Errorf("price must be greater then or equal to 0")
	}
	menuItem := &models.MenuItem{
		Name:                 name,
		Description:          description,
		Category:             category,
		Price:                price,
		IsAvailable:          isAvailable,
		CustomizationOptions: customization,
		Allergens:            allergens,
	}
	if err := h.menuRepo.CreateMenuItem(menuItem); err != nil {
		return nil, fmt.Errorf("failed to created")
	}
	return menuItem, nil
}
func (h *menuService) GetMenuItems() ([]*models.MenuItem, error) {
	return nil, nil
}
func (h *menuService) GetMenuItem(id int64) (*models.MenuItem, error) {
	return nil, nil
}
func (h *menuService) UpdateMenuItem(id int64, name, description, category string, price float64, isAvailable bool, customization map[string]any, allergens []string) (*models.MenuItem, error) {
	return nil, nil
}
func (h *menuService) DeleteMenuItem(id int64) error {
	return nil
}
