package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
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
	ID                   int                  `json:"id" db:"id"`
	Name                 string               `json:"name" db:"name"`
	Description          string               `json:"description" db:"description"`
	Price                float64              `json:"price" db:"price"`
	Category             MenuCategory         `json:"category" db:"category"`
	IsAvailable          bool                 `json:"is_available" db:"is_available"`
	CustomizationOptions CustomizationOptions `json:"customization_options" db:"customization_options"`
	Allergens            Allergens            `json:"allergens" db:"allergens"`
	CreatedAt            time.Time            `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time            `json:"updated_at" db:"updated_at"`
	Ingredients          []MenuItemIngredient `json:"ingredients,omitempty"`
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

type (
	CustomizationOptions map[string]interface{}
	Allergens            []string
)

// Implement driver.Valuer for CustomizationOptions
func (co CustomizationOptions) Value() (driver.Value, error) {
	if co == nil {
		return nil, nil
	}
	// Convert to JSON
	data, err := json.Marshal(co)
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

// Implement sql.Scanner for CustomizationOptions
func (co *CustomizationOptions) Scan(value interface{}) error {
	if value == nil {
		*co = make(CustomizationOptions)
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into CustomizationOptions", value)
	}

	return json.Unmarshal(data, co)
}

// Implement driver.Valuer for string arrays (allergens)
func (a Allergens) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	if len(a) == 0 {
		return "{}", nil
	}

	// Format as PostgreSQL array: {item1,item2,item3}
	return fmt.Sprintf("{%s}", strings.Join(a, ",")), nil
}

// Implement sql.Scanner for string arrays
func (a *Allergens) Scan(value interface{}) error {
	if value == nil {
		*a = Allergens{}
		return nil
	}

	var str string
	switch v := value.(type) {
	case string:
		str = v
	case []byte:
		str = string(v)
	default:
		return fmt.Errorf("cannot scan %T into Allergens", value)
	}

	// Parse PostgreSQL array format: {item1,item2,item3}
	if len(str) < 2 || str[0] != '{' || str[len(str)-1] != '}' {
		*a = Allergens{}
		return nil
	}

	content := str[1 : len(str)-1]
	if content == "" {
		*a = Allergens{}
		return nil
	}

	*a = Allergens(strings.Split(content, ","))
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

// Helper methods for Allergens
func (a Allergens) Contains(allergen string) bool {
	for _, item := range a {
		if item == allergen {
			return true
		}
	}
	return false
}

func (a Allergens) String() string {
	return strings.Join(a, ", ")
}
