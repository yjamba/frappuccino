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
	GetMenuItem(ctx context.Context, id int64) (*models.MenuItem, error)
	UpdateMenuItem(ctx context.Context, id int64, name, description string, category models.MenuCategory, price float64, isAvailable bool, customization map[string]any, allergens []string) (*models.MenuItem, error)
	DeleteMenuItem(ctx context.Context, id int64) error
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
		return nil, fmt.Errorf("price must be greater than or equal to 0")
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

	createdItem, err := h.menuRepo.CreateMenuItem(ctx, menuItem)
	if err != nil {
		return nil, fmt.Errorf("failed to create menu item: %w", err)
	}
	return createdItem, nil
}

func (h *menuService) GetMenuItems(ctx context.Context) ([]*models.MenuItem, error) {
	return h.menuRepo.GetMenuItems(ctx)
}

func (h *menuService) GetMenuItem(ctx context.Context, id int64) (*models.MenuItem, error) {
	return h.menuRepo.GetMenuItem(ctx, id)
}

func (h *menuService) UpdateMenuItem(ctx context.Context, id int64, name, description string, category models.MenuCategory, price float64, isAvailable bool, customization map[string]any, allergens []string) (*models.MenuItem, error) {
	existingItem, err := h.menuRepo.GetMenuItem(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch menu item: %w", err)
	}
	if existingItem == nil {
		return nil, fmt.Errorf("menu item with id %d not found", id)
	}

	existingItem.Name = name
	existingItem.Description = description
	existingItem.Category = category
	existingItem.Price = price
	existingItem.IsAvailable = isAvailable
	existingItem.CustomizationOptions = customization
	existingItem.Allergens = allergens

	if err := h.menuRepo.UpdateMenuItem(ctx, existingItem); err != nil {
		return nil, fmt.Errorf("failed to update menu item: %w", err)
	}
	return existingItem, nil
}

func (h *menuService) DeleteMenuItem(ctx context.Context, id int64) error {
	return h.menuRepo.DeleteMenuItem(ctx, id)
}
