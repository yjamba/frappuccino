// internal/service/order_service.go
package service

import (
	"context"
	"fmt"
	"log/slog"

	"frappuccino/internal/dal"
	"frappuccino/internal/models"
)

// OrderService interface defines order business logic
type OrderService interface {
	CreateOrder(ctx context.Context, order models.Order) (*models.Order, error)
	GetOrderByID(ctx context.Context, id int) (*models.Order, error)
	GetAllOrders(ctx context.Context) ([]models.Order, error)
	UpdateOrder(ctx context.Context, order models.Order) error
	DeleteOrder(ctx context.Context, id int) error
	CloseOrder(ctx context.Context, id int) error
	ValidateOrder(order models.Order) error
}

type orderService struct {
	orderRepo dal.OrderRepository
}

// NewOrderService creates a new order service
func NewOrderService(orderRepo dal.OrderRepository) OrderService {
	return &orderService{
		orderRepo: orderRepo,
	}
}

// CreateOrder creates a new order with validation
func (s *orderService) CreateOrder(ctx context.Context, order models.Order) (*models.Order, error) {
	// Validate order
	if err := s.ValidateOrder(order); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Set default values
	if order.Status == "" {
		order.Status = models.OrderStatusPending
	}

	if order.SpecialInstructions == nil {
		order.SpecialInstructions = make(map[string]interface{})
	}

	// TODO: Calculate total amount based on menu items (Person 2 dependency)
	// For now, use the provided total amount or calculate basic total
	if order.TotalAmount == 0 && len(order.Items) > 0 {
		var total float64
		for _, item := range order.Items {
			total += item.PriceAtTime * float64(item.Quantity)
		}
		order.TotalAmount = total
	}

	// Create order
	createdOrder, err := s.orderRepo.Create(ctx, order)
	if err != nil {
		slog.Error("Failed to create order", "error", err, "customer", order.CustomerName)
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	slog.Info("Order created successfully", "order_id", createdOrder.ID, "customer", order.CustomerName)
	return createdOrder, nil
}

// GetOrderByID retrieves an order by ID
func (s *orderService) GetOrderByID(ctx context.Context, id int) (*models.Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid order ID: %d", id)
	}

	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		slog.Error("Failed to get order", "error", err, "order_id", id)
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return order, nil
}

// GetAllOrders retrieves all orders
func (s *orderService) GetAllOrders(ctx context.Context) ([]models.Order, error) {
	orders, err := s.orderRepo.GetAll(ctx)
	if err != nil {
		slog.Error("Failed to get all orders", "error", err)
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}

	return orders, nil
}

// UpdateOrder updates an existing order
func (s *orderService) UpdateOrder(ctx context.Context, order models.Order) error {
	if order.ID <= 0 {
		return fmt.Errorf("invalid order ID: %d", order.ID)
	}

	// Validate order
	if err := s.ValidateOrder(order); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Check if order exists
	existingOrder, err := s.orderRepo.GetByID(ctx, order.ID)
	if err != nil {
		return fmt.Errorf("order not found: %w", err)
	}

	// Business rule: Don't allow updating completed or cancelled orders
	if existingOrder.Status == models.OrderStatusCompleted || existingOrder.Status == models.OrderStatusCancelled {
		return fmt.Errorf("cannot update order with status: %s", existingOrder.Status)
	}

	err = s.orderRepo.Update(ctx, order)
	if err != nil {
		slog.Error("Failed to update order", "error", err, "order_id", order.ID)
		return fmt.Errorf("failed to update order: %w", err)
	}

	slog.Info("Order updated successfully", "order_id", order.ID)
	return nil
}

// DeleteOrder deletes an order
func (s *orderService) DeleteOrder(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid order ID: %d", id)
	}

	// Check if order exists and get its status
	existingOrder, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("order not found: %w", err)
	}

	// Business rule: Don't allow deleting completed orders (for audit purposes)
	if existingOrder.Status == models.OrderStatusCompleted {
		return fmt.Errorf("cannot delete completed order")
	}

	err = s.orderRepo.Delete(ctx, id)
	if err != nil {
		slog.Error("Failed to delete order", "error", err, "order_id", id)
		return fmt.Errorf("failed to delete order: %w", err)
	}

	slog.Info("Order deleted successfully", "order_id", id)
	return nil
}

// CloseOrder closes an order
func (s *orderService) CloseOrder(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid order ID: %d", id)
	}

	err := s.orderRepo.CloseOrder(ctx, id)
	if err != nil {
		slog.Error("Failed to close order", "error", err, "order_id", id)
		return fmt.Errorf("failed to close order: %w", err)
	}

	slog.Info("Order closed successfully", "order_id", id)
	return nil
}

// ValidateOrder validates order data
func (s *orderService) ValidateOrder(order models.Order) error {
	if order.CustomerName == "" {
		return fmt.Errorf("customer name is required")
	}

	if len(order.CustomerName) > 100 {
		return fmt.Errorf("customer name too long (max 100 characters)")
	}

	if len(order.Items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}

	// Validate order items
	for i, item := range order.Items {
		if item.MenuItemID <= 0 {
			return fmt.Errorf("invalid menu item ID at index %d", i)
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("invalid quantity at index %d", i)
		}
		if item.PriceAtTime < 0 {
			return fmt.Errorf("invalid price at index %d", i)
		}
	}

	// Validate total amount
	if order.TotalAmount < 0 {
		return fmt.Errorf("total amount cannot be negative")
	}

	return nil
}
