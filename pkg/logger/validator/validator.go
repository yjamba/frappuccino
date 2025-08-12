// pkg/validator/validator.go
package validator

import (
	"fmt"
	"regexp"
	"strings"

	"frappuccino/internal/models"
)

// Basic validation patterns
var namePattern = regexp.MustCompile(`^[a-zA-Z\s'-]{1,100}$`)

// ValidateOrder validates an order structure
func ValidateOrder(order models.Order) error {
	// Validate customer name
	if err := ValidateCustomerName(order.CustomerName); err != nil {
		return err
	}

	// Validate order items
	if len(order.Items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}

	if len(order.Items) > 50 { // Reasonable limit
		return fmt.Errorf("order cannot contain more than 50 items")
	}

	// Validate each order item
	for i, item := range order.Items {
		if err := ValidateOrderItem(item, i); err != nil {
			return err
		}
	}

	// Validate status if provided
	if order.Status != "" {
		if err := ValidateOrderStatus(order.Status); err != nil {
			return err
		}
	}

	// Validate total amount if provided
	if order.TotalAmount < 0 {
		return fmt.Errorf("total amount cannot be negative")
	}

	if order.TotalAmount > 10000 { // Reasonable upper limit
		return fmt.Errorf("total amount exceeds maximum allowed value")
	}

	return nil
}

// ValidateCustomerName validates customer name
func ValidateCustomerName(name string) error {
	name = strings.TrimSpace(name)

	if name == "" {
		return fmt.Errorf("customer name is required")
	}

	if len(name) < 2 {
		return fmt.Errorf("customer name must be at least 2 characters long")
	}

	if len(name) > 100 {
		return fmt.Errorf("customer name cannot exceed 100 characters")
	}

	if !namePattern.MatchString(name) {
		return fmt.Errorf("customer name contains invalid characters")
	}

	return nil
}

// ValidateOrderItem validates an individual order item
func ValidateOrderItem(item models.OrderItem, index int) error {
	if item.MenuItemID <= 0 {
		return fmt.Errorf("invalid menu item ID at index %d", index)
	}

	if item.Quantity <= 0 {
		return fmt.Errorf("quantity must be positive at index %d", index)
	}

	if item.Quantity > 100 { // Reasonable limit per item
		return fmt.Errorf("quantity too high at index %d (maximum 100)", index)
	}

	if item.PriceAtTime < 0 {
		return fmt.Errorf("price cannot be negative at index %d", index)
	}

	if item.PriceAtTime > 1000 { // Reasonable upper limit per item
		return fmt.Errorf("price too high at index %d", index)
	}

	return nil
}

// ValidateOrderStatus validates order status
func ValidateOrderStatus(status models.OrderStatus) error {
	switch status {
	case models.OrderStatusPending,
		models.OrderStatusConfirmed,
		models.OrderStatusPreparing,
		models.OrderStatusReady,
		models.OrderStatusCompleted,
		models.OrderStatusCancelled:
		return nil
	default:
		return fmt.Errorf("invalid order status: %s", status)
	}
}

// ValidateMenuItem validates a menu item (Person 2 responsibility, included for completeness)
func ValidateMenuItem(item models.MenuItem) error {
	// TODO: Implement when Person 2 work begins
	// Basic validation for now
	if strings.TrimSpace(item.Name) == "" {
		return fmt.Errorf("menu item name is required")
	}

	if item.Price < 0 {
		return fmt.Errorf("menu item price cannot be negative")
	}

	return nil
}

// ValidateInventoryItem validates an inventory item (Person 2 responsibility, included for completeness)
func ValidateInventoryItem(item models.InventoryItem) error {
	// TODO: Implement when Person 2 work begins
	// Basic validation for now
	if strings.TrimSpace(item.Name) == "" {
		return fmt.Errorf("inventory item name is required")
	}

	if item.Quantity < 0 {
		return fmt.Errorf("inventory quantity cannot be negative")
	}

	return nil
}

// ValidateID validates a generic ID
func ValidateID(id int, entityType string) error {
	if id <= 0 {
		return fmt.Errorf("invalid %s ID: must be positive", entityType)
	}
	return nil
}

// ValidatePagination validates pagination parameters
func ValidatePagination(page, pageSize int) error {
	if page < 1 {
		return fmt.Errorf("page number must be at least 1")
	}

	if pageSize < 1 {
		return fmt.Errorf("page size must be at least 1")
	}

	if pageSize > 100 {
		return fmt.Errorf("page size cannot exceed 100")
	}

	return nil
}
