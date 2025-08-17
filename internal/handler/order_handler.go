package handler

import (
	"context"
	"encoding/json"
	"frappuccino/internal/models"
	"frappuccino/internal/service"
	"frappuccino/pkg/logger"
	"frappuccino/pkg/validator"
	"net/http"
	"strconv"
	"time"
)

type OrderHandler struct {
	orderService service.OrderService
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderService service.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

// CreateOrder handles POST /orders
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		logger.Error("Failed to decode order JSON", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate the order
	if err := validator.ValidateOrder(order); err != nil {
		logger.Error("Order validation failed", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	createdOrder, err := h.orderService.CreateOrder(ctx, order)
	if err != nil {
		logger.Error("Failed to create order", "error", err)
		// Check if it's a business logic error (e.g., insufficient inventory)
		if isBusinessLogicError(err) {
			writeErrorResponse(w, http.StatusBadRequest, err.Error())
		} else {
			writeErrorResponse(w, http.StatusBadRequest, "Failed to create order")
		}
		return
	}

	writeJSONResponse(w, http.StatusCreated, createdOrder)
	logger.Info("Order created successfully", "order_id", createdOrder.ID)
}

// GetOrders handles GET /orders
func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	orders, err := h.orderService.GetAllOrders(ctx)
	if err != nil {
		logger.Error("Failed to get orders", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Failed to retrieve orders")
		return
	}

	writeJSONResponse(w, http.StatusOK, orders)
}

// GetOrder handles GET /orders/{id}
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Error("Invalid order ID", "id", idStr, "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	order, err := h.orderService.GetOrderByID(ctx, id)
	if err != nil {
		logger.Error("Failed to get order", "order_id", id, "error", err)
		// Check if it's a "not found" error
		if isNotFoundError(err) {
			writeErrorResponse(w, http.StatusNotFound, "Order not found")
		} else {
			writeErrorResponse(w, http.StatusBadRequest, "Failed to retrieve order")
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, order)
}

// UpdateOrder handles PUT /orders/{id}
func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Error("Invalid order ID", "id", idStr, "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		logger.Error("Failed to decode order JSON", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Set the ID from the URL
	order.ID = id

	// Validate the order
	if err := validator.ValidateOrder(order); err != nil {
		logger.Error("Order validation failed", "error", err)
		writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	err = h.orderService.UpdateOrder(ctx, order)
	if err != nil {
		logger.Error("Failed to update order", "order_id", id, "error", err)
		if isNotFoundError(err) {
			writeErrorResponse(w, http.StatusNotFound, "Order not found")
		} else if isBusinessLogicError(err) {
			writeErrorResponse(w, http.StatusBadRequest, err.Error())
		} else {
			writeErrorResponse(w, http.StatusBadRequest, "Failed to update order")
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, map[string]string{"message": "Order updated successfully"})
	logger.Info("Order updated successfully", "order_id", id)
}

// DeleteOrder handles DELETE /orders/{id}
func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Error("Invalid order ID", "id", idStr, "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	err = h.orderService.DeleteOrder(ctx, id)
	if err != nil {
		logger.Error("Failed to delete order", "order_id", id, "error", err)
		if isNotFoundError(err) {
			writeErrorResponse(w, http.StatusNotFound, "Order not found")
		} else {
			writeErrorResponse(w, http.StatusBadRequest, "Failed to delete order")
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, map[string]string{"message": "Order deleted successfully"})
	logger.Info("Order deleted successfully", "order_id", id)
}

// CloseOrder handles POST /orders/{id}/close
func (h *OrderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		logger.Error("Invalid order ID", "id", idStr, "error", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	err = h.orderService.CloseOrder(ctx, id)
	if err != nil {
		logger.Error("Failed to close order", "order_id", id, "error", err)
		if isNotFoundError(err) {
			writeErrorResponse(w, http.StatusNotFound, "Order not found")
		} else if isBusinessLogicError(err) {
			writeErrorResponse(w, http.StatusBadRequest, err.Error())
		} else {
			writeErrorResponse(w, http.StatusBadRequest, "Failed to close order")
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, map[string]string{"message": "Order closed successfully"})
	logger.Info("Order closed successfully", "order_id", id)
}

// Helper functions for HTTP responses
func writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response", "error", err)
	}
}

func writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := map[string]interface{}{
		"status code": statusCode,
		"error":       message,
	}

	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		logger.Error("Failed to encode error response", "error", err)
	}
}

// Helper functions to determine error types
func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return errMsg == "order not found" ||
		errMsg == "no rows in result set" ||
		errMsg == "sql: no rows in result set"
}

func isBusinessLogicError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return errMsg == "insufficient inventory" ||
		errMsg == "order already closed" ||
		errMsg == "invalid order status" ||
		errMsg == "cannot modify completed order"
}
