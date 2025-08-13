package service

import (
	"context"
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/internal/models"
)

type MenuService interface {
	CreateMenuItem(ctx context.Context, name, description string, category models.MenuCategory, price float64, isAvailable bool, customization map[string]any, allergens []string) (*models.MenuItem, error)
	GetMenuItems(ctx context.Context) ([]*models.MenuItem, error)
	GetMenuItem(id int, ctx context.Context) (*models.MenuItem, error)
	UpdateMenuItem(id int, name, description string, category models.MenuCategory, price float64, isAvailable bool, customization map[string]any, allergens []string, ctx context.Context) (*models.MenuItem, error)
	DeleteMenuItem(id int, ctx context.Context) error
}

type menuService struct {
	menuRepo dal.MenuRepository
}

func NewMenuService(menuRepo dal.MenuRepository) MenuService {
	return &menuService{menuRepo: menuRepo}
}
func (h *menuService) CreateMenuItem(ctx context.Context, name, description string, category models.MenuCategory, price float64, isAvailable bool, customization map[string]any, allergens []string) (*models.MenuItem, error) {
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
	createdItem, err := h.menuRepo.CreateMenuItem(ctx, menuItem);  if err != nil {
		return nil, fmt.Errorf("failed to created %w", err)
	}
	return createdItem, nil
}
func (h *menuService) GetMenuItems(ctx context.Context) ([]*models.MenuItem, error) {
	return nil, nil
}
func (h *menuService) GetMenuItem(id int, ctx context.Context) (*models.MenuItem, error) {
	return nil, nil
}
func (h *menuService) UpdateMenuItem(id int, name, description, category string, price float64, isAvailable bool, customization map[string]any, allergens []string, ctx context.Context) (*models.MenuItem, error) {
	return nil, nil
}
func (h *menuService) DeleteMenuItem(id int, ctx context.Context) error {
	return nil
}
