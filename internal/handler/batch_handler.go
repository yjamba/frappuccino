package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"frappuccino/internal/models"
	"frappuccino/internal/service"
	"frappuccino/pkg/logger"
)

type BatchHandler struct {
	orderService     service.OrderService
	inventoryService service.InventoryService
	reportService    service.ReportService
}

// NewBatchHandler creates a new batch handler
func NewBatchHandler(orderService service.OrderService, inventoryService service.InventoryService, reportService service.ReportService) *BatchHandler {
	return &BatchHandler{
		orderService:     orderService,
		inventoryService: inventoryService,
		reportService:    reportService,
	}
}

// ProcessBatchOrders handles POST /orders/batch-process
func (h *BatchHandler) ProcessBatchOrders(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second) // Longer timeout for batch operations
	defer cancel()

	var batchRequest models.BatchOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&batchRequest); err != nil {
		logger.Error("Failed to decode batch order request", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate the batch request
	if err := h.validateBatchRequest(batchRequest); err != nil {
		logger.Error("Batch order validation failed", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	// Process the batch orders
	response, err := h.processBatchOrdersLogic(ctx, batchRequest.Orders)
	if err != nil {
		logger.Error("Failed to process batch orders", "error", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to process batch orders")
		return
	}

	writeJSONResponse(w, http.StatusOK, response)
	logger.Info("Batch orders processed successfully",
		"total_orders", response.Summary.TotalOrders,
		"accepted", response.Summary.Accepted,
		"rejected", response.Summary.Rejected,
		"total_revenue", response.Summary.TotalRevenue)
}

// GetNumberOfOrderedItems handles GET /orders/numberOfOrderedItems
func (h *BatchHandler) GetNumberOfOrderedItems(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Parse query parameters
	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")

	// Convert empty strings to nil pointers
	var startDatePtr, endDatePtr *string
	if startDate != "" {
		startDatePtr = &startDate
	}
	if endDate != "" {
		endDatePtr = &endDate
	}

	response, err := h.reportService.GetNumberOfOrderedItems(ctx, startDatePtr, endDatePtr)
	if err != nil {
		logger.Error("Failed to get number of ordered items", "error", err, "startDate", startDate, "endDate", endDate)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSONResponse(w, http.StatusOK, response)
	logger.Info("Number of ordered items retrieved successfully", "startDate", startDate, "endDate", endDate, "items_count", len(response))
}

// validateBatchRequest validates the batch order request
func (h *BatchHandler) validateBatchRequest(request models.BatchOrderRequest) error {
	if len(request.Orders) == 0 {
		return fmt.Errorf("batch request must contain at least one order")
	}

	if len(request.Orders) > 50 { // Limit batch size
		return fmt.Errorf("batch size too large (max 50 orders)")
	}

	for i, order := range request.Orders {
		if err := h.validateOrderRequest(order, i); err != nil {
			return err
		}
	}

	return nil
}

// validateOrderRequest validates a single order request
func (h *BatchHandler) validateOrderRequest(order models.OrderRequest, index int) error {
	if order.CustomerName == "" {
		return fmt.Errorf("customer name is required for order %d", index+1)
	}

	if len(order.CustomerName) > 100 {
		return fmt.Errorf("customer name too long for order %d (max 100 characters)", index+1)
	}

	if len(order.Items) == 0 {
		return fmt.Errorf("order %d must contain at least one item", index+1)
	}

	if len(order.Items) > 20 { // Reasonable limit per order
		return fmt.Errorf("too many items in order %d (max 20)", index+1)
	}

	for j, item := range order.Items {
		if item.MenuItemID <= 0 {
			return fmt.Errorf("invalid menu item ID in order %d, item %d", index+1, j+1)
		}

		if item.Quantity <= 0 {
			return fmt.Errorf("quantity must be positive in order %d, item %d", index+1, j+1)
		}

		if item.Quantity > 100 { // Reasonable quantity limit
			return fmt.Errorf("quantity too high in order %d, item %d (max 100)", index+1, j+1)
		}
	}

	return nil
}

// processBatchOrdersLogic handles the core logic for batch processing
func (h *BatchHandler) processBatchOrdersLogic(ctx context.Context, orderRequests []models.OrderRequest) (*models.BatchOrderResponse, error) {
	response := &models.BatchOrderResponse{
		ProcessedOrders: make([]models.ProcessedOrder, 0),
		Summary: models.OrderSummary{
			TotalOrders:      len(orderRequests),
			Accepted:         0,
			Rejected:         0,
			TotalRevenue:     0,
			InventoryUpdates: make([]models.InventoryUpdate, 0),
		},
	}

	inventoryUpdates := make(map[int]*models.InventoryUpdate)

	for _, orderReq := range orderRequests {
		processedOrder := models.ProcessedOrder{
			CustomerName: orderReq.CustomerName,
			Status:       "rejected",
			Total:        0,
		}

		// Check inventory availability and calculate total
		canFulfill := true
		totalAmount := float64(0)
		requiredIngredients := make(map[int]float64)

		for _, item := range orderReq.Items {
			// Get menu item details (this would need to be implemented in your service)
			// For now, we'll simulate this check
			menuItem, err := h.getMenuItemDetails(ctx, item.MenuItemID)
			if err != nil {
				processedOrder.Reason = fmt.Sprintf("Menu item %d not found", item.MenuItemID)
				canFulfill = false
				break
			}

			totalAmount += menuItem.Price * float64(item.Quantity)

			// Check ingredient requirements
			for _, ingredient := range menuItem.Ingredients {
				requiredQty := ingredient.QuantityNeeded * float64(item.Quantity)
				requiredIngredients[ingredient.IngredientID] += requiredQty
			}
		}

		if canFulfill {
			// Check inventory availability
			for ingredientID, requiredQty := range requiredIngredients {
				available, err := h.checkInventoryAvailability(ctx, ingredientID, requiredQty)
				if err != nil || !available {
					processedOrder.Reason = "Insufficient inventory"
					canFulfill = false
					break
				}
			}
		}

		if canFulfill {
			// Create the order
			order := models.Order{
				CustomerName: orderReq.CustomerName,
				Status:       models.OrderStatusPending,
				TotalAmount:  totalAmount,
			}

			// Convert order items
			for _, item := range orderReq.Items {
				menuItem, _ := h.getMenuItemDetails(ctx, item.MenuItemID)
				order.Items = append(order.Items, models.OrderItem{
					MenuItemID:  item.MenuItemID,
					Quantity:    item.Quantity,
					PriceAtTime: menuItem.Price,
				})
			}

			createdOrder, err := h.orderService.CreateOrder(ctx, order)
			if err != nil {
				processedOrder.Reason = "Failed to create order"
			} else {
				processedOrder.OrderID = &createdOrder.ID
				processedOrder.Status = "accepted"
				processedOrder.Total = totalAmount
				response.Summary.Accepted++
				response.Summary.TotalRevenue += totalAmount

				// Update inventory and track changes
				for ingredientID, usedQty := range requiredIngredients {
					if update, exists := inventoryUpdates[ingredientID]; exists {
						update.QuantityUsed += usedQty
					} else {
						ingredient, _ := h.getIngredientDetails(ctx, ingredientID)
						inventoryUpdates[ingredientID] = &models.InventoryUpdate{
							IngredientID: ingredientID,
							Name:         ingredient.Name,
							QuantityUsed: usedQty,
							Remaining:    ingredient.Quantity - usedQty,
						}
					}
				}
			}
		} else {
			response.Summary.Rejected++
		}

		response.ProcessedOrders = append(response.ProcessedOrders, processedOrder)
	}

	// Convert inventory updates map to slice
	for _, update := range inventoryUpdates {
		response.Summary.InventoryUpdates = append(response.Summary.InventoryUpdates, *update)
	}

	return response, nil
}

// Helper methods (these would need to be implemented based on your services)
func (h *BatchHandler) getMenuItemDetails(ctx context.Context, menuItemID int) (*models.MenuItem, error) {
	// This should call your menu service to get menu item details
	// For now, returning a mock implementation
	return &models.MenuItem{
		ID:    menuItemID,
		Name:  "Mock Item",
		Price: 10.0,
		Ingredients: []models.MenuItemIngredient{
			{
				IngredientID:   1,
				QuantityNeeded: 1.0,
			},
		},
	}, nil
}

func (h *BatchHandler) checkInventoryAvailability(ctx context.Context, ingredientID int, requiredQty float64) (bool, error) {
	// This should call your inventory service to check availability
	// For now, returning true as a mock
	return true, nil
}

func (h *BatchHandler) getIngredientDetails(ctx context.Context, ingredientID int) (*models.InventoryItem, error) {
	// This should call your inventory service to get ingredient details
	// For now, returning a mock implementation
	return &models.InventoryItem{
		IngredientID: ingredientID,
		Name:         "Mock Ingredient",
		Quantity:     100.0,
	}, nil
}
