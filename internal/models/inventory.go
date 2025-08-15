package models

import (
	"time"
)

// UnitType represents units of measurement
type UnitType string

const (
	UnitGrams  UnitType = "g"
	UnitML     UnitType = "ml"
	UnitKG     UnitType = "kg"
	UnitLiters UnitType = "l"
	UnitPieces UnitType = "pieces"
	UnitShots  UnitType = "shots"
)

// TransactionType represents inventory transaction types
type TransactionType string

const (
	TransactionPurchase   TransactionType = "purchase"
	TransactionUsage      TransactionType = "usage"
	TransactionWaste      TransactionType = "waste"
	TransactionAdjustment TransactionType = "adjustment"
)

// InventoryItem represents an inventory item
type InventoryItem struct {
	IngredientID int       `json:"ingredient_id" db:"ingredient_id"`
	Name         string    `json:"name" db:"name"`
	Quantity     float64   `json:"quantity" db:"quantity"`
	Unit         UnitType  `json:"unit" db:"unit"`
	MinimumStock float64   `json:"minimum_stock" db:"minimum_stock"`
	CostPerUnit  float64   `json:"cost_per_unit" db:"cost_per_unit"`
	LastUpdated  time.Time `json:"last_updated" db:"last_updated"`
}

// InventoryTransaction represents inventory movements
type InventoryTransaction struct {
	ID            int             `json:"id" db:"id"`
	IngredientID  int             `json:"ingredient_id" db:"ingredient_id"`
	TransType     TransactionType `json:"transaction_type" db:"transaction_type"`
	Quantity      float64         `json:"quantity" db:"quantity"`
	ReferenceID   *int            `json:"reference_id" db:"reference_id"`
	ReferenceType *string         `json:"reference_type" db:"reference_type"`
	Notes         *string         `json:"notes" db:"notes"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}	

// LeftoverItem for getLeftOvers endpoint
type LeftoverItem struct {
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Price    float64 `json:"price"` // This might be cost_per_unit * quantity
}

// PaginatedLeftovers for getLeftOvers response
type PaginatedLeftovers struct {
	CurrentPage int            `json:"currentPage"`
	HasNextPage bool           `json:"hasNextPage"`
	PageSize    int            `json:"pageSize"`
	TotalPages  int            `json:"totalPages"`
	Data        []LeftoverItem `json:"data"`
}

// IsLowStock checks if inventory item is below minimum stock
func (i *InventoryItem) IsLowStock() bool {
	return i.Quantity <= i.MinimumStock
}

// CalculateTotalValue calculates total value of inventory item
func (i *InventoryItem) CalculateTotalValue() float64 {
	return i.Quantity * i.CostPerUnit
}

// CanFulfillOrder checks if there's enough quantity for an order
func (i *InventoryItem) CanFulfillOrder(requiredQuantity float64) bool {
	return i.Quantity >= requiredQuantity
}

// UpdateQuantity updates the quantity and last updated time
func (i *InventoryItem) UpdateQuantity(newQuantity float64) {
	i.Quantity = newQuantity
	i.LastUpdated = time.Now()
}
