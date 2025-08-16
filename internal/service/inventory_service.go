package service

import (
	"context"
	"fmt"

	"frappuccino/internal/models"
)

// InventoryRepository — интерфейс для работы с хранилищем данных
type InventoryRepository interface {
	CreateInventoryItem(ctx context.Context, item *models.InventoryItem) error
	GetInventoryItems(ctx context.Context) ([]*models.InventoryItem, error)
	GetInventoryItem(ctx context.Context, id int) (*models.InventoryItem, error)
	UpdateInventoryItem(ctx context.Context, item *models.InventoryItem) error
	DeleteInventoryItem(ctx context.Context, id int) error
	GetLeftOvers(ctx context.Context, sortBy string, page, pageSize int) ([]models.LeftoverItem, int, error)
}

// InventoryService — интерфейс сервисного слоя
type InventoryService interface {
	CreateInventoryItem(ctx context.Context, name string, unit models.UnitType, quantity float64) (*models.InventoryItem, error)
	GetInventoryItems(ctx context.Context) ([]*models.InventoryItem, error)
	GetInventoryItem(ctx context.Context, id int) (*models.InventoryItem, error)
	UpdateInventoryItem(ctx context.Context, id int, name string, unit models.UnitType, quantity float64) (*models.InventoryItem, error)
	DeleteInventoryItem(ctx context.Context, id int) error
	GetLeftOvers(ctx context.Context, sortBy string, page, pageSize int) (*models.PaginatedLeftovers, error)
}

type inventoryService struct {
	repo InventoryRepository
}

func NewInventoryService(r InventoryRepository) InventoryService {
	return &inventoryService{repo: r}
}

func (s *inventoryService) CreateInventoryItem(ctx context.Context, name string, unit models.UnitType, quantity float64) (*models.InventoryItem, error) {
	if name == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}
	if quantity < 0 {
		return nil, fmt.Errorf("quantity must be >= 0")
	}

	item := &models.InventoryItem{
		Name:     name,
		Unit:     unit,
		Quantity: quantity,
	}

	if err := s.repo.CreateInventoryItem(ctx, item); err != nil {
		return nil, fmt.Errorf("failed to create inventory item: %w", err)
	}
	return item, nil
}

func (s *inventoryService) GetInventoryItems(ctx context.Context) ([]*models.InventoryItem, error) {
	return s.repo.GetInventoryItems(ctx)
}

func (s *inventoryService) GetInventoryItem(ctx context.Context, id int) (*models.InventoryItem, error) {
	return s.repo.GetInventoryItem(ctx, id)
}

func (s *inventoryService) UpdateInventoryItem(ctx context.Context, id int, name string, unit models.UnitType, quantity float64) (*models.InventoryItem, error) {
	item, err := s.repo.GetInventoryItem(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory item: %w", err)
	}
	if item == nil {
		return nil, fmt.Errorf("inventory item not found")
	}

	item.Name = name
	item.Unit = unit
	item.Quantity = quantity

	if err := s.repo.UpdateInventoryItem(ctx, item); err != nil {
		return nil, fmt.Errorf("failed to update inventory item: %w", err)
	}
	return item, nil
}

func (s *inventoryService) DeleteInventoryItem(ctx context.Context, id int) error {
	return s.repo.DeleteInventoryItem(ctx, id)
}

func (s *inventoryService) GetLeftOvers(ctx context.Context, sortBy string, page, pageSize int) (*models.PaginatedLeftovers, error) {
	// Validate parameters
	if page < 1 {
		return nil, fmt.Errorf("page must be greater than 0")
	}
	if pageSize < 1 || pageSize > 100 {
		return nil, fmt.Errorf("pageSize must be between 1 and 100")
	}

	// Get leftovers data and total count from repository
	items, totalCount, err := s.repo.GetLeftOvers(ctx, sortBy, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to get leftovers: %w", err)
	}

	// Calculate pagination metadata
	totalPages := (totalCount + pageSize - 1) / pageSize // Ceiling division
	hasNextPage := page < totalPages

	// Create response structure
	response := &models.PaginatedLeftovers{
		CurrentPage: page,
		HasNextPage: hasNextPage,
		PageSize:    pageSize,
		TotalPages:  totalPages,
		Data:        items,
	}

	// Ensure Data is never nil
	if response.Data == nil {
		response.Data = []models.LeftoverItem{}
	}

	return response, nil
}
