package dal

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"

	"frappuccino/internal/db"
	"frappuccino/internal/models"
)

// OrderRepository defines methods for order data access
type OrderRepository interface {
	Create(ctx context.Context, order models.Order) (*models.Order, error)
	CreateWithTx(ctx context.Context, tx *sql.Tx, order models.Order) (*models.Order, error)
	GetByID(ctx context.Context, id int) (*models.Order, error)
	GetAll(ctx context.Context) ([]models.Order, error)
	Update(ctx context.Context, order models.Order) error
	Delete(ctx context.Context, id int) error
	CloseOrder(ctx context.Context, id int) error
	GetOrderItems(ctx context.Context, orderID int) ([]models.OrderItem, error)
	AddOrderStatusHistory(ctx context.Context, tx *sql.Tx, orderID int, status models.OrderStatus, notes *string) error
	// Person 2 methods (included for interface completeness)
	GetNumberOfOrderedItems(ctx context.Context, startDate, endDate *string) (map[string]int, error)
	ProcessBatchOrders(ctx context.Context, requests []models.OrderRequest) (*models.BatchOrderResponse, error)
}

type orderRepository struct {
	db        *db.DB
	txManager db.TransactionManager
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(database *db.DB, txManager db.TransactionManager) OrderRepository {
	return &orderRepository{
		db:        database,
		txManager: txManager,
	}
}

// Create creates a new order
func (r *orderRepository) Create(ctx context.Context, order models.Order) (*models.Order, error) {
	var createdOrder *models.Order
	var err error

	err = r.txManager.WithTransaction(ctx, func(tx *sql.Tx) error {
		createdOrder, err = r.CreateWithTx(ctx, tx, order)
		return err
	})

	return createdOrder, err
}

// CreateWithTx creates a new order within a transaction
func (r *orderRepository) CreateWithTx(ctx context.Context, tx *sql.Tx, order models.Order) (*models.Order, error) {
	// Insert the order
	query := `
		INSERT INTO orders (customer_name, status, total_amount, special_instructions)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`

	specialInstructionsJSON, err := json.Marshal(order.SpecialInstructions)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal special instructions: %w", err)
	}

	var newOrder models.Order
	err = tx.QueryRowContext(ctx, query,
		order.CustomerName,
		order.Status,
		order.TotalAmount,
		specialInstructionsJSON,
	).Scan(&newOrder.ID, &newOrder.CreatedAt, &newOrder.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Copy other fields
	newOrder.CustomerName = order.CustomerName
	newOrder.Status = order.Status
	newOrder.TotalAmount = order.TotalAmount
	newOrder.SpecialInstructions = order.SpecialInstructions

	// Insert order items
	for _, item := range order.Items {
		itemQuery := `
			INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_time, customizations)
			VALUES ($1, $2, $3, $4, $5)`

		customizationsJSON, err := json.Marshal(item.Customizations)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal customizations: %w", err)
		}

		_, err = tx.ExecContext(ctx, itemQuery,
			newOrder.ID,
			item.MenuItemID,
			item.Quantity,
			item.PriceAtTime,
			customizationsJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create order item: %w", err)
		}
	}

	// Add initial status history
	err = r.AddOrderStatusHistory(ctx, tx, newOrder.ID, order.Status, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to add status history: %w", err)
	}

	// Get the complete order with items
	completeOrder, err := r.getOrderWithItems(ctx, tx, newOrder.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get complete order: %w", err)
	}

	slog.Info("Order created successfully", "order_id", newOrder.ID, "customer", order.CustomerName)
	return completeOrder, nil
}

// GetByID retrieves an order by ID
func (r *orderRepository) GetByID(ctx context.Context, id int) (*models.Order, error) {
	return r.getOrderWithItems(ctx, r.db.DB, id)
}

// GetAll retrieves all orders
func (r *orderRepository) GetAll(ctx context.Context) ([]models.Order, error) {
	query := `
		SELECT id, customer_name, status, total_amount, special_instructions, created_at, updated_at
		FROM orders
		ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query orders: %w", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		var specialInstructionsJSON []byte

		err := rows.Scan(
			&order.ID,
			&order.CustomerName,
			&order.Status,
			&order.TotalAmount,
			&specialInstructionsJSON,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		// Parse special instructions
		if len(specialInstructionsJSON) > 0 {
			err = json.Unmarshal(specialInstructionsJSON, &order.SpecialInstructions)
			if err != nil {
				slog.Warn("Failed to unmarshal special instructions", "order_id", order.ID)
				order.SpecialInstructions = make(map[string]interface{})
			}
		} else {
			order.SpecialInstructions = make(map[string]interface{})
		}

		// Get order items
		items, err := r.GetOrderItems(ctx, order.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get order items for order %d: %w", order.ID, err)
		}
		order.Items = items

		orders = append(orders, order)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over orders: %w", err)
	}

	return orders, nil
}

// Update updates an existing order
func (r *orderRepository) Update(ctx context.Context, order models.Order) error {
	return r.txManager.WithTransaction(ctx, func(tx *sql.Tx) error {
		// Update the order
		query := `
			UPDATE orders 
			SET customer_name = $1, status = $2, total_amount = $3, special_instructions = $4, updated_at = CURRENT_TIMESTAMP
			WHERE id = $5`

		specialInstructionsJSON, err := json.Marshal(order.SpecialInstructions)
		if err != nil {
			return fmt.Errorf("failed to marshal special instructions: %w", err)
		}

		result, err := tx.ExecContext(ctx, query,
			order.CustomerName,
			order.Status,
			order.TotalAmount,
			specialInstructionsJSON,
			order.ID,
		)
		if err != nil {
			return fmt.Errorf("failed to update order: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to get rows affected: %w", err)
		}

		if rowsAffected == 0 {
			return fmt.Errorf("order with id %d not found", order.ID)
		}

		slog.Info("Order updated successfully", "order_id", order.ID)
		return nil
	})
}

// Delete deletes an order
func (r *orderRepository) Delete(ctx context.Context, id int) error {
	return r.txManager.WithTransaction(ctx, func(tx *sql.Tx) error {
		query := `DELETE FROM orders WHERE id = $1`

		result, err := tx.ExecContext(ctx, query, id)
		if err != nil {
			return fmt.Errorf("failed to delete order: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("failed to get rows affected: %w", err)
		}

		if rowsAffected == 0 {
			return fmt.Errorf("order with id %d not found", id)
		}

		slog.Info("Order deleted successfully", "order_id", id)
		return nil
	})
}

// CloseOrder closes an order by setting status to completed
func (r *orderRepository) CloseOrder(ctx context.Context, id int) error {
	return r.txManager.WithTransaction(ctx, func(tx *sql.Tx) error {
		// First, check if order exists and is not already closed
		checkQuery := `SELECT status FROM orders WHERE id = $1`
		var currentStatus models.OrderStatus
		err := tx.QueryRowContext(ctx, checkQuery, id).Scan(&currentStatus)
		if err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("order with id %d not found", id)
			}
			return fmt.Errorf("failed to check order status: %w", err)
		}

		if currentStatus == models.OrderStatusCompleted || currentStatus == models.OrderStatusCancelled {
			return fmt.Errorf("order with id %d is already %s", id, currentStatus)
		}

		// Update status to completed
		updateQuery := `
			UPDATE orders 
			SET status = $1, updated_at = CURRENT_TIMESTAMP
			WHERE id = $2`

		_, err = tx.ExecContext(ctx, updateQuery, models.OrderStatusCompleted, id)
		if err != nil {
			return fmt.Errorf("failed to close order: %w", err)
		}

		// Add status history
		err = r.AddOrderStatusHistory(ctx, tx, id, models.OrderStatusCompleted, nil)
		if err != nil {
			return fmt.Errorf("failed to add status history: %w", err)
		}

		slog.Info("Order closed successfully", "order_id", id)
		return nil
	})
}

// GetOrderItems retrieves items for a specific order
func (r *orderRepository) GetOrderItems(ctx context.Context, orderID int) ([]models.OrderItem, error) {
	query := `
		SELECT oi.id, oi.order_id, oi.menu_item_id, oi.quantity, oi.price_at_time, 
		       oi.customizations, oi.created_at, mi.name as menu_item_name
		FROM order_items oi
		LEFT JOIN menu_items mi ON oi.menu_item_id = mi.id
		WHERE oi.order_id = $1
		ORDER BY oi.id`

	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to query order items: %w", err)
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		var customizationsJSON []byte
		var menuItemName sql.NullString

		err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.MenuItemID,
			&item.Quantity,
			&item.PriceAtTime,
			&customizationsJSON,
			&item.CreatedAt,
			&menuItemName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}

		// Parse customizations
		if len(customizationsJSON) > 0 {
			err = json.Unmarshal(customizationsJSON, &item.Customizations)
			if err != nil {
				slog.Warn("Failed to unmarshal customizations", "order_item_id", item.ID)
				item.Customizations = make(map[string]interface{})
			}
		} else {
			item.Customizations = make(map[string]interface{})
		}

		if menuItemName.Valid {
			item.MenuItemName = menuItemName.String
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over order items: %w", err)
	}

	return items, nil
}

// AddOrderStatusHistory adds a status change record
func (r *orderRepository) AddOrderStatusHistory(ctx context.Context, tx *sql.Tx, orderID int, status models.OrderStatus, notes *string) error {
	query := `
		INSERT INTO order_status_history (order_id, status, notes)
		VALUES ($1, $2, $3)`

	_, err := tx.ExecContext(ctx, query, orderID, status, notes)
	if err != nil {
		return fmt.Errorf("failed to add order status history: %w", err)
	}

	return nil
}

// getOrderWithItems is a helper function to get an order with its items
func (r *orderRepository) getOrderWithItems(ctx context.Context, queryable interface{}, orderID int) (*models.Order, error) {
	// First get the order
	query := `
		SELECT id, customer_name, status, total_amount, special_instructions, created_at, updated_at
		FROM orders
		WHERE id = $1`

	var order models.Order
	var specialInstructionsJSON []byte

	var err error
	switch q := queryable.(type) {
	case *sql.DB:
		err = q.QueryRowContext(ctx, query, orderID).Scan(
			&order.ID,
			&order.CustomerName,
			&order.Status,
			&order.TotalAmount,
			&specialInstructionsJSON,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
	case *sql.Tx:
		err = q.QueryRowContext(ctx, query, orderID).Scan(
			&order.ID,
			&order.CustomerName,
			&order.Status,
			&order.TotalAmount,
			&specialInstructionsJSON,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
	default:
		return nil, fmt.Errorf("unsupported queryable type")
	}

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order with id %d not found", orderID)
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	// Parse special instructions
	if len(specialInstructionsJSON) > 0 {
		err = json.Unmarshal(specialInstructionsJSON, &order.SpecialInstructions)
		if err != nil {
			slog.Warn("Failed to unmarshal special instructions", "order_id", order.ID)
			order.SpecialInstructions = make(map[string]interface{})
		}
	} else {
		order.SpecialInstructions = make(map[string]interface{})
	}

	// Get order items
	items, err := r.GetOrderItems(ctx, order.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}
	order.Items = items

	return &order, nil
}

func (r *orderRepository) GetNumberOfOrderedItems(ctx context.Context, startDate, endDate *string) (map[string]int, error) {
	query := `
		SELECT mi.name, COALESCE(SUM(oi.quantity), 0)::int as total_ordered
		FROM menu_items mi
		LEFT JOIN order_items oi ON mi.id = oi.menu_item_id
		LEFT JOIN orders o ON oi.order_id = o.id
		WHERE ($1::text IS NULL OR o.created_at >= $1::date)
		  AND ($2::text IS NULL OR o.created_at <= $2::date + INTERVAL '1 day')
		  AND (o.status != 'cancelled' OR o.status IS NULL)
		GROUP BY mi.id, mi.name
		ORDER BY mi.name`

	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to query ordered items: %w", err)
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

func (r *orderRepository) ProcessBatchOrders(ctx context.Context, requests []models.OrderRequest) (*models.BatchOrderResponse, error) {
	var processedOrders []models.ProcessedOrder
	var totalRevenue float64
	var accepted, rejected int
	inventoryUpdates := make(map[int]*models.InventoryUpdate)

	err := r.txManager.WithTransaction(ctx, func(tx *sql.Tx) error {
		for _, orderReq := range requests {
			processed, err := r.processSingleBatchOrder(ctx, tx, orderReq, inventoryUpdates)
			if err != nil {
				return fmt.Errorf("failed to process order for customer %s: %w", orderReq.CustomerName, err)
			}

			processedOrders = append(processedOrders, *processed)
			if processed.Status == "accepted" {
				accepted++
				totalRevenue += processed.Total
			} else {
				rejected++
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("batch order processing failed: %w", err)
	}

	// Convert inventory updates map to slice
	var inventoryUpdateSlice []models.InventoryUpdate
	for _, update := range inventoryUpdates {
		inventoryUpdateSlice = append(inventoryUpdateSlice, *update)
	}

	response := &models.BatchOrderResponse{
		ProcessedOrders: processedOrders,
		Summary: models.OrderSummary{
			TotalOrders:      len(requests),
			Accepted:         accepted,
			Rejected:         rejected,
			TotalRevenue:     totalRevenue,
			InventoryUpdates: inventoryUpdateSlice,
		},
	}

	return response, nil
}

// Helper function to process a single order in batch
func (r *orderRepository) processSingleBatchOrder(ctx context.Context, tx *sql.Tx, orderReq models.OrderRequest, inventoryUpdates map[int]*models.InventoryUpdate) (*models.ProcessedOrder, error) {
	// Check inventory availability and calculate total
	var orderItems []models.OrderItem
	var totalAmount float64

	for _, itemReq := range orderReq.Items {
		// Get menu item details
		menuQuery := `SELECT price FROM menu_items WHERE id = $1 AND is_available = true`
		var price float64
		err := tx.QueryRowContext(ctx, menuQuery, itemReq.MenuItemID).Scan(&price)
		if err != nil {
			if err == sql.ErrNoRows {
				return &models.ProcessedOrder{
					CustomerName: orderReq.CustomerName,
					Status:       "rejected",
					Total:        0,
					Reason:       "menu item not available",
				}, nil
			}
			return nil, err
		}

		// Check if we have enough ingredients
		ingredientQuery := `
			SELECT i.ingredient_id, i.name, i.quantity, mii.quantity_needed
			FROM menu_item_ingredients mii
			JOIN inventory i ON mii.ingredient_id = i.ingredient_id
			WHERE mii.menu_item_id = $1`

		ingredientRows, err := tx.QueryContext(ctx, ingredientQuery, itemReq.MenuItemID)
		if err != nil {
			return nil, err
		}

		hasInsufficientInventory := false
		var requiredIngredients []struct {
			id       int
			name     string
			current  float64
			required float64
		}

		for ingredientRows.Next() {
			var ing struct {
				id       int
				name     string
				current  float64
				required float64
			}
			err := ingredientRows.Scan(&ing.id, &ing.name, &ing.current, &ing.required)
			if err != nil {
				ingredientRows.Close()
				return nil, err
			}

			totalRequired := ing.required * float64(itemReq.Quantity)
			if ing.current < totalRequired {
				hasInsufficientInventory = true
			}
			ing.required = totalRequired
			requiredIngredients = append(requiredIngredients, ing)
		}
		ingredientRows.Close()

		if hasInsufficientInventory {
			return &models.ProcessedOrder{
				CustomerName: orderReq.CustomerName,
				Status:       "rejected",
				Total:        0,
				Reason:       "insufficient_inventory",
			}, nil
		}

		// Update inventory tracking
		for _, ing := range requiredIngredients {
			if existing, exists := inventoryUpdates[ing.id]; exists {
				existing.QuantityUsed += ing.required
				existing.Remaining -= ing.required
			} else {
				inventoryUpdates[ing.id] = &models.InventoryUpdate{
					IngredientID: ing.id,
					Name:         ing.name,
					QuantityUsed: ing.required,
					Remaining:    ing.current - ing.required,
				}
			}
		}

		totalAmount += price * float64(itemReq.Quantity)
		orderItems = append(orderItems, models.OrderItem{
			MenuItemID:     itemReq.MenuItemID,
			Quantity:       itemReq.Quantity,
			PriceAtTime:    price,
			Customizations: make(map[string]interface{}),
		})
	}

	// Create the order
	order := models.Order{
		CustomerName:        orderReq.CustomerName,
		Status:              models.OrderStatusPending,
		TotalAmount:         totalAmount,
		SpecialInstructions: make(map[string]interface{}),
		Items:               orderItems,
	}

	createdOrder, err := r.CreateWithTx(ctx, tx, order)
	if err != nil {
		return nil, err
	}

	// Update inventory
	for _, ing := range inventoryUpdates {
		updateInventoryQuery := `
			UPDATE inventory 
			SET quantity = quantity - $1, last_updated = CURRENT_TIMESTAMP 
			WHERE ingredient_id = $2`
		_, err = tx.ExecContext(ctx, updateInventoryQuery, ing.QuantityUsed, ing.IngredientID)
		if err != nil {
			return nil, err
		}

		// Record inventory transaction
		transactionQuery := `
			INSERT INTO inventory_transactions (ingredient_id, transaction_type, quantity, reference_id, reference_type, notes)
			VALUES ($1, 'usage', $2, $3, 'order', 'Batch order usage')`
		_, err = tx.ExecContext(ctx, transactionQuery, ing.IngredientID, -ing.QuantityUsed, createdOrder.ID)
		if err != nil {
			return nil, err
		}
	}

	return &models.ProcessedOrder{
		OrderID:      &createdOrder.ID,
		CustomerName: orderReq.CustomerName,
		Status:       "accepted",
		Total:        totalAmount,
	}, nil
}
