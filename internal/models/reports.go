package models

// NumberOfOrderedItemsResponse for /orders/numberOfOrderedItems
type NumberOfOrderedItemsResponse map[string]int

// OrderedItemsByPeriodResponse for /reports/orderedItemsByPeriod
type OrderedItemsByPeriodResponse struct {
	Period       string                   `json:"period"`
	Month        string                   `json:"month,omitempty"`
	Year         string                   `json:"year,omitempty"`
	OrderedItems []map[string]interface{} `json:"orderedItems"`
}

// SearchResult for full-text search
type SearchResult struct {
	MenuItems    []SearchMenuItem `json:"menu_items"`
	Orders       []SearchOrder    `json:"orders"`
	TotalMatches int              `json:"total_matches"`
}

type SearchMenuItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Relevance   float64 `json:"relevance"`
}

type SearchOrder struct {
	ID           string   `json:"id"`
	CustomerName string   `json:"customer_name"`
	Items        []string `json:"items"`
	Total        float64  `json:"total"`
	Relevance    float64  `json:"relevance"`
}

// TotalSalesResponse for /reports/total-sales
type TotalSalesResponse struct {
	TotalSales float64 `json:"total_sales"`
}

// PopularItemsResponse for /reports/popular-items
type PopularItemsResponse []PopularItem

// Pagination utility
type PaginationParams struct {
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	SortBy   string `json:"sortBy"`
}

func (p *PaginationParams) Validate() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 10
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
}

func (p *PaginationParams) GetOffset() int {
	return (p.Page - 1) * p.PageSize
}

func CalculateTotalPages(totalRecords, pageSize int) int {
	if totalRecords == 0 {
		return 0
	}
	return (totalRecords + pageSize - 1) / pageSize
}
