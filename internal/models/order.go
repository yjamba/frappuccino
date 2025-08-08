package models

import "time"

type Order struct {
	ID           int64       `json:"id"`
	CustomerName string      `json:"customer_name"`
	Items        []OrderItem `json:"items"`
	Status       string      `json:"status"`
	SpecialNote  string      `json:"special_note"`
	CreatedAt    time.Time   `json:"created_at"`
	CloseAt      *time.Time  `json:"close_at"`
	Total        float64     `json:"total"`
}

type OrderItem struct {
	OrderID   int64   `json:"order_id"`
	MenuID    int64   `json:"menu_id"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}
