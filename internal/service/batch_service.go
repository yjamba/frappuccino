package service

import (
	"context"
	"fmt"
	"log/slog"

	"frappuccino/internal/dal"
	"frappuccino/internal/models"
)

// BatchService handles bulk operations
type BatchService interface {
	ProcessBatchOrders(ctx context.Context, requests []models.OrderRequest) (*models.BatchOrderResponse, error)
}

type batchService struct {
	orderRepo     dal.OrderRepository
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

// NewBatchService creates a new batch service
func NewBatchService(orderRepo dal.OrderRepository, menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) BatchService {
	return &batchService{
		orderRepo:     orderRepo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

// ProcessBatchOrders processes multiple orders with inventory consistency
func (s *batchService) ProcessBatchOrders(ctx context.Context, requests []models.OrderRequest) (*models.BatchOrderResponse, error) {
	slog.Info("Starting batch order processing", "order_count", len(requests))

	response, err := s.orderRepo.ProcessBatchOrders(ctx, requests)
	if err != nil {
		slog.Error("Batch order processing failed", "error", err)
		return nil, fmt.Errorf("batch processing failed: %w", err)
	}

	slog.Info("Batch order processing completed",
		"total", response.Summary.TotalOrders,
		"accepted", response.Summary.Accepted,
		"rejected", response.Summary.Rejected,
		"revenue", response.Summary.TotalRevenue)

	return response, nil
}
