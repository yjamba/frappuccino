package models

import "time"

type InventoryItem struct {
	ID           int       `json:"ingredient_id"`
	Name         string    `json:"name"`
	Quantity     float64   `json:"quantity"`
	Unit         string    `json:"unit"`
	MinimumStock float64   `json:"minimum_stock"`
	CostPerUnit  float64   `json:"cost_per_unit"`
	LastUpdated  time.Time `json:"last_updated"`
}
