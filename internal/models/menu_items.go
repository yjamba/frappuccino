package models

import "time"

type MenuItem struct {
	ID          int64                `json:"id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Price       float64              `json:"price"`
	Categories  []string             `json:"categories"`
	Metadata    map[string]any       `json:"metadata"`
	Ingredients []MenuItemIngredient `json:"ingredients"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

type MenuItemIngredient struct {
	MenuItemID   int64   `json:"menu_item_id"`
	IngredientID int64   `json:"ingredient_id"`
	Quantity     float64 `json:"quantity"`
}
