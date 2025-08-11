package models

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// MenuCategory represents menu item categories
type MenuCategory string

const (
	CategoryCoffee   MenuCategory = "coffee"
	CategoryTea      MenuCategory = "tea"
	CategoryPastry   MenuCategory = "pastry"
	CategorySandwich MenuCategory = "sandwich"
	CategoryDessert  MenuCategory = "dessert"
	CategoryBeverage MenuCategory = "beverage"
)

// MenuItem represents a menu item
type MenuItem struct {
	ID                   int                    `json:"id" db:"id"`
	Name                 string                 `json:"name" db:"name"`
	Description          string                 `json:"description" db:"description"`
	Price                float64                `json:"price" db:"price"`
	Category             MenuCategory           `json:"category" db:"category"`
	IsAvailable          bool                   `json:"is_available" db:"is_available"`
	CustomizationOptions map[string]interface{} `json:"customization_options" db:"customization_options"`
	Allergens            []string               `json:"allergens" db:"allergens"`
	CreatedAt            time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time              `json:"updated_at" db:"updated_at"`
	Ingredients          []MenuItemIngredient   `json:"ingredients,omitempty"`
}

// MenuItemIngredient represents ingredients needed for a menu item
type MenuItemIngredient struct {
	ID             int     `json:"id" db:"id"`
	MenuItemID     int     `json:"menu_item_id" db:"menu_item_id"`
	IngredientID   int     `json:"ingredient_id" db:"ingredient_id"`
	QuantityNeeded float64 `json:"quantity_needed" db:"quantity_needed"`
	IngredientName string  `json:"ingredient_name,omitempty"`
	IngredientUnit string  `json:"ingredient_unit,omitempty"`
}

// PriceHistory tracks price changes
type PriceHistory struct {
	ID            int       `json:"id" db:"id"`
	MenuItemID    int       `json:"menu_item_id" db:"menu_item_id"`
	Price         float64   `json:"price" db:"price"`
	EffectiveDate time.Time `json:"effective_date" db:"effective_date"`
}

// PopularItem for reports
type PopularItem struct {
	MenuItemID   int     `json:"menu_item_id"`
	Name         string  `json:"name"`
	TotalOrdered int     `json:"total_ordered"`
	Revenue      float64 `json:"revenue"`
}

// Implement driver.Valuer for string arrays (allergens)
func (s []string) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return fmt.Sprintf("{%s}", joinStrings(s, ",")), nil
}

// Implement sql.Scanner for string arrays
func (s *[]string) Scan(value interface{}) error {
	if value == nil {
		*s = []string{}
		return nil
	}

	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("cannot scan %T into []string", value)
	}

	// Parse PostgreSQL array format {item1,item2,item3}
	if len(str) < 2 || str[0] != '{' || str[len(str)-1] != '}' {
		*s = []string{}
		return nil
	}

	content := str[1 : len(str)-1]
	if content == "" {
		*s = []string{}
		return nil
	}

	*s = splitString(content, ",")
	return nil
}

// Helper functions
func joinStrings(slice []string, sep string) string {
	if len(slice) == 0 {
		return ""
	}
	result := slice[0]
	for i := 1; i < len(slice); i++ {
		result += sep + slice[i]
	}
	return result
}

func splitString(s, sep string) []string {
	if s == "" {
		return []string{}
	}

	var result []string
	var current string

	for _, char := range s {
		if string(char) == sep {
			result = append(result, current)
			current = ""
		} else {
			current += string(char)
		}
	}
	result = append(result, current)

	return result
}
