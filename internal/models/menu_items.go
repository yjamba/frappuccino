package models

import "time"

type MenuItem struct {
	ID                   int64          `json:"id"`
	Name                 string         `json:"name"`
	Description          string         `json:"description"`
	Price                float64        `json:"price"`
	Category             string         `json:"category"`
	IsAvailable          bool           `json:"is_available"`
	CustomizationOptions map[string]any `json:"customization_options"`
	Allergens            []string       `json:"allergens"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
}

type MenuItemIngredient struct {
	ID            int64   `json:"id"`
	MenuItemID    int64   `json:"menu_item_id"`
	IngredientID  int64   `json:"ingredient_id"`
	QuantityNeeded float64 `json:"quantity_needed"`
}
