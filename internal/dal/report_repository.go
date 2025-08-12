package dal

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"frappuccino/internal/db"
	"frappuccino/internal/models"
)

// ReportRepository defines methods for report data access
type ReportRepository interface {
	GetTotalSales(ctx context.Context) (float64, error)
	GetPopularItems(ctx context.Context) ([]models.PopularItem, error)
	GetOrderedItemsByPeriod(ctx context.Context, period, month, year string) (*models.OrderedItemsByPeriodResponse, error)
	SearchFullText(ctx context.Context, query, filter string, minPrice, maxPrice *float64) (*models.SearchResult, error)
	GetNumberOfOrderedItems(ctx context.Context, startDate, endDate *string) (map[string]int, error)
}

type reportRepository struct {
	db *db.DB
}

// NewReportRepository creates a new report repository
func NewReportRepository(database *db.DB) ReportRepository {
	return &reportRepository{
		db: database,
	}
}

// GetTotalSales returns the total sales amount from all completed orders
func (r *reportRepository) GetTotalSales(ctx context.Context) (float64, error) {
	query := `
		SELECT COALESCE(SUM(total_amount), 0) as total_sales
		FROM orders 
		WHERE status = 'completed'`

	var totalSales float64
	err := r.db.QueryRowContext(ctx, query).Scan(&totalSales)
	if err != nil {
		slog.Error("Failed to get total sales", "error", err)
		return 0, fmt.Errorf("failed to get total sales: %w", err)
	}

	return totalSales, nil
}

// GetPopularItems returns a list of popular menu items based on order frequency
func (r *reportRepository) GetPopularItems(ctx context.Context) ([]models.PopularItem, error) {
	query := `
		SELECT 
			mi.id as menu_item_id,
			mi.name,
			COALESCE(SUM(oi.quantity), 0) as total_ordered,
			COALESCE(SUM(oi.quantity * oi.price_at_time), 0) as revenue
		FROM menu_items mi
		LEFT JOIN order_items oi ON mi.id = oi.menu_item_id
		LEFT JOIN orders o ON oi.order_id = o.id
		WHERE o.status IN ('completed', 'ready') OR o.status IS NULL
		GROUP BY mi.id, mi.name
		ORDER BY total_ordered DESC, revenue DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query popular items: %w", err)
	}
	defer rows.Close()

	var items []models.PopularItem
	for rows.Next() {
		var item models.PopularItem
		err := rows.Scan(
			&item.MenuItemID,
			&item.Name,
			&item.TotalOrdered,
			&item.Revenue,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan popular item: %w", err)
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over popular items: %w", err)
	}

	return items, nil
}

// GetOrderedItemsByPeriod returns order counts grouped by period
func (r *reportRepository) GetOrderedItemsByPeriod(ctx context.Context, period, month, year string) (*models.OrderedItemsByPeriodResponse, error) {
	var query string
	var args []interface{}
	response := &models.OrderedItemsByPeriodResponse{
		Period: period,
	}

	if period == "day" {
		if month == "" {
			return nil, fmt.Errorf("month parameter is required for day period")
		}

		response.Month = month

		// Convert month name to number
		monthNum := getMonthNumber(month)
		if monthNum == 0 {
			return nil, fmt.Errorf("invalid month: %s", month)
		}

		// Default to current year if not provided
		yearStr := year
		if yearStr == "" {
			yearStr = "2024" // You might want to use current year
		}

		query = `
			SELECT 
				EXTRACT(DAY FROM created_at) as day,
				COUNT(*) as order_count
			FROM orders
			WHERE EXTRACT(MONTH FROM created_at) = $1
			AND EXTRACT(YEAR FROM created_at) = $2
			GROUP BY EXTRACT(DAY FROM created_at)
			ORDER BY day`

		args = []interface{}{monthNum, yearStr}

	} else if period == "month" {
		yearStr := year
		if yearStr == "" {
			yearStr = "2024"
		}

		response.Year = yearStr

		query = `
			SELECT 
				EXTRACT(MONTH FROM created_at) as month,
				COUNT(*) as order_count
			FROM orders
			WHERE EXTRACT(YEAR FROM created_at) = $1
			GROUP BY EXTRACT(MONTH FROM created_at)
			ORDER BY month`

		args = []interface{}{yearStr}

	} else {
		return nil, fmt.Errorf("invalid period: %s. Must be 'day' or 'month'", period)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query ordered items by period: %w", err)
	}
	defer rows.Close()

	var orderedItems []map[string]interface{}
	for rows.Next() {
		var periodValue int
		var count int

		err := rows.Scan(&periodValue, &count)
		if err != nil {
			return nil, fmt.Errorf("failed to scan period data: %w", err)
		}

		var item map[string]interface{}
		if period == "day" {
			item = map[string]interface{}{
				fmt.Sprintf("%d", periodValue): count,
			}
		} else {
			monthName := getMonthName(periodValue)
			item = map[string]interface{}{
				monthName: count,
			}
		}

		orderedItems = append(orderedItems, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over period data: %w", err)
	}

	response.OrderedItems = orderedItems
	return response, nil
}

// SearchFullText performs full-text search across menu items and orders
func (r *reportRepository) SearchFullText(ctx context.Context, query, filter string, minPrice, maxPrice *float64) (*models.SearchResult, error) {
	result := &models.SearchResult{
		MenuItems: []models.SearchMenuItem{},
		Orders:    []models.SearchOrder{},
	}

	filters := strings.Split(filter, ",")
	if len(filters) == 0 || (len(filters) == 1 && filters[0] == "all") {
		filters = []string{"menu", "orders"}
	}

	// Search menu items
	if contains(filters, "menu") || contains(filters, "all") {
		menuItems, err := r.searchMenuItems(ctx, query, minPrice, maxPrice)
		if err != nil {
			return nil, fmt.Errorf("failed to search menu items: %w", err)
		}
		result.MenuItems = menuItems
	}

	// Search orders
	if contains(filters, "orders") || contains(filters, "all") {
		orders, err := r.searchOrders(ctx, query, minPrice, maxPrice)
		if err != nil {
			return nil, fmt.Errorf("failed to search orders: %w", err)
		}
		result.Orders = orders
	}

	result.TotalMatches = len(result.MenuItems) + len(result.Orders)
	return result, nil
}

// searchMenuItems searches through menu items
func (r *reportRepository) searchMenuItems(ctx context.Context, query string, minPrice, maxPrice *float64) ([]models.SearchMenuItem, error) {
	sqlQuery := `
		SELECT 
			id, name, description, price,
			ts_rank(to_tsvector('english', name || ' ' || description), plainto_tsquery('english', $1)) as relevance
		FROM menu_items
		WHERE to_tsvector('english', name || ' ' || description) @@ plainto_tsquery('english', $1)`

	args := []interface{}{query}
	argIndex := 2

	if minPrice != nil {
		sqlQuery += fmt.Sprintf(" AND price >= $%d", argIndex)
		args = append(args, *minPrice)
		argIndex++
	}

	if maxPrice != nil {
		sqlQuery += fmt.Sprintf(" AND price <= $%d", argIndex)
		args = append(args, *maxPrice)
	}

	sqlQuery += " ORDER BY relevance DESC"

	rows, err := r.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to search menu items: %w", err)
	}
	defer rows.Close()

	var items []models.SearchMenuItem
	for rows.Next() {
		var item models.SearchMenuItem
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.Price,
			&item.Relevance,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan menu item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// searchOrders searches through orders
func (r *reportRepository) searchOrders(ctx context.Context, query string, minPrice, maxPrice *float64) ([]models.SearchOrder, error) {
	sqlQuery := `
		SELECT DISTINCT
			o.id, o.customer_name, o.total_amount,
			ts_rank(to_tsvector('english', o.customer_name), plainto_tsquery('english', $1)) as relevance,
			array_agg(mi.name) as item_names
		FROM orders o
		LEFT JOIN order_items oi ON o.id = oi.order_id
		LEFT JOIN menu_items mi ON oi.menu_item_id = mi.id
		WHERE to_tsvector('english', o.customer_name) @@ plainto_tsquery('english', $1)`

	args := []interface{}{query}
	argIndex := 2

	if minPrice != nil {
		sqlQuery += fmt.Sprintf(" AND o.total_amount >= $%d", argIndex)
		args = append(args, *minPrice)
		argIndex++
	}

	if maxPrice != nil {
		sqlQuery += fmt.Sprintf(" AND o.total_amount <= $%d", argIndex)
		args = append(args, *maxPrice)
	}

	sqlQuery += " GROUP BY o.id, o.customer_name, o.total_amount ORDER BY relevance DESC"

	rows, err := r.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to search orders: %w", err)
	}
	defer rows.Close()

	var orders []models.SearchOrder
	for rows.Next() {
		var order models.SearchOrder
		var itemNames []sql.NullString

		err := rows.Scan(
			&order.ID,
			&order.CustomerName,
			&order.Total,
			&order.Relevance,
			&itemNames,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		// Convert nullable strings to regular strings
		order.Items = make([]string, 0)
		for _, item := range itemNames {
			if item.Valid {
				order.Items = append(order.Items, item.String)
			}
		}

		orders = append(orders, order)
	}

	return orders, nil
}

// GetNumberOfOrderedItems returns count of ordered items within date range
func (r *reportRepository) GetNumberOfOrderedItems(ctx context.Context, startDate, endDate *string) (map[string]int, error) {
	query := `
		SELECT 
			mi.name,
			COALESCE(SUM(oi.quantity), 0) as total_quantity
		FROM menu_items mi
		LEFT JOIN order_items oi ON mi.id = oi.menu_item_id
		LEFT JOIN orders o ON oi.order_id = o.id`

	var args []interface{}
	var conditions []string

	if startDate != nil && *startDate != "" {
		conditions = append(conditions, "o.created_at >= $1::date")
		args = append(args, *startDate)
	}

	if endDate != nil && *endDate != "" {
		paramIndex := len(args) + 1
		conditions = append(conditions, fmt.Sprintf("o.created_at <= $%d::date", paramIndex))
		args = append(args, *endDate)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " GROUP BY mi.id, mi.name ORDER BY mi.name"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get ordered items count: %w", err)
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var itemName string
		var quantity int

		err := rows.Scan(&itemName, &quantity)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ordered item: %w", err)
		}

		result[itemName] = quantity
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over ordered items: %w", err)
	}

	return result, nil
}

// Helper functions
func getMonthNumber(month string) int {
	months := map[string]int{
		"january": 1, "february": 2, "march": 3, "april": 4,
		"may": 5, "june": 6, "july": 7, "august": 8,
		"september": 9, "october": 10, "november": 11, "december": 12,
	}
	return months[strings.ToLower(month)]
}

func getMonthName(monthNum int) string {
	months := []string{
		"", "january", "february", "march", "april", "may", "june",
		"july", "august", "september", "october", "november", "december",
	}
	if monthNum >= 1 && monthNum <= 12 {
		return months[monthNum]
	}
	return "unknown"
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if strings.TrimSpace(s) == item {
			return true
		}
	}
	return false
}
