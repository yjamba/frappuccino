package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusPreparing OrderStatus = "preparing"
	OrderStatusReady     OrderStatus = "ready"
	OrderStatusCompleted OrderStatus = "completed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// Order represents an order in the system
type Order struct {
	ID                  int                    `json:"id" db:"id"`
	CustomerName        string                 `json:"customer_name" db:"customer_name"`
	Status              OrderStatus            `json:"status" db:"status"`
	TotalAmount         float64                `json:"total_amount" db:"total_amount"`
	SpecialInstructions map[string]interface{} `json:"special_instructions" db:"special_instructions"`
	CreatedAt           time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at" db:"updated_at"`
	Items               []OrderItem            `json:"items,omitempty"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID             int                    `json:"id" db:"id"`
	OrderID        int                    `json:"order_id" db:"order_id"`
	MenuItemID     int                    `json:"menu_item_id" db:"menu_item_id"`
	Quantity       int                    `json:"quantity" db:"quantity"`
	PriceAtTime    float64                `json:"price_at_time" db:"price_at_time"`
	Customizations map[string]interface{} `json:"customizations" db:"customizations"`
	CreatedAt      time.Time              `json:"created_at" db:"created_at"`
	// For response purposes
	MenuItemName string `json:"menu_item_name,omitempty"`
}

// OrderStatusHistory tracks status changes
type OrderStatusHistory struct {
	ID        int         `json:"id" db:"id"`
	OrderID   int         `json:"order_id" db:"order_id"`
	Status    OrderStatus `json:"status" db:"status"`
	ChangedAt time.Time   `json:"changed_at" db:"changed_at"`
	Notes     *string     `json:"notes" db:"notes"`
}

// BatchOrderRequest for bulk processing
type BatchOrderRequest struct {
	Orders []OrderRequest `json:"orders"`
}

type OrderRequest struct {
	CustomerName string         `json:"customer_name"`
	Items        []OrderItemReq `json:"items"`
}

type OrderItemReq struct {
	MenuItemID int `json:"menu_item_id"`
	Quantity   int `json:"quantity"`
}

// BatchOrderResponse for bulk processing
type BatchOrderResponse struct {
	ProcessedOrders []ProcessedOrder `json:"processed_orders"`
	Summary         OrderSummary     `json:"summary"`
}

type ProcessedOrder struct {
	OrderID      *int    `json:"order_id"`
	CustomerName string  `json:"customer_name"`
	Status       string  `json:"status"`
	Total        float64 `json:"total"`
	Reason       string  `json:"reason,omitempty"`
}

type OrderSummary struct {
	TotalOrders      int               `json:"total_orders"`
	Accepted         int               `json:"accepted"`
	Rejected         int               `json:"rejected"`
	TotalRevenue     float64           `json:"total_revenue"`
	InventoryUpdates []InventoryUpdate `json:"inventory_updates"`
}

type InventoryUpdate struct {
	IngredientID int     `json:"ingredient_id"`
	Name         string  `json:"name"`
	QuantityUsed float64 `json:"quantity_used"`
	Remaining    float64 `json:"remaining"`
}

type (
	SpecialInstructions map[string]interface{}
	Customizations      map[string]interface{}
)

// Implement driver.Valuer for JSONB fields
func (si SpecialInstructions) Value() (driver.Value, error) {
	if si == nil {
		return nil, nil
	}
	return json.Marshal(si)
}

// Implement sql.Scanner for JSONB fields
func (si *SpecialInstructions) Scan(value interface{}) error {
	if value == nil {
		*si = make(SpecialInstructions)
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into SpecialInstructions", value)
	}

	return json.Unmarshal(bytes, si)
}

// Implement driver.Valuer for Customizations
func (c Customizations) Value() (driver.Value, error) {
	if c == nil {
		return nil, nil
	}
	return json.Marshal(c)
}

// Implement sql.Scanner for Customizations
func (c *Customizations) Scan(value interface{}) error {
	if value == nil {
		*c = make(Customizations)
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into Customizations", value)
	}

	return json.Unmarshal(bytes, c)
}
