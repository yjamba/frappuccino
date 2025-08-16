package dal

import (
	"context"
	"database/sql"
	"fmt"

	"frappuccino/internal/db"
	"frappuccino/internal/models"
)

type InventoryRepository interface {
	CreateInventoryItem(ctx context.Context, inventoryItem *models.InventoryItem) error
	GetInventoryItems(ctx context.Context) ([]*models.InventoryItem, error)
	GetInventoryItem(ctx context.Context, id int) (*models.InventoryItem, error)
	UpdateInventoryItem(ctx context.Context, inventoryItem *models.InventoryItem) error
	DeleteInventoryItem(ctx context.Context, id int) error
	GetLeftOvers(ctx context.Context, sortBy string, page, pageSize int) ([]models.LeftoverItem, int, error)
}

type inventoryRepository struct {
	db        *db.DB
	txManager db.TransactionManager
}

func NewInventoryRepository(db *db.DB, txManager db.TransactionManager) InventoryRepository {
	return &inventoryRepository{
		db:        db,
		txManager: txManager,
	}
}

func (h *inventoryRepository) CreateInventoryItem(ctx context.Context, item *models.InventoryItem) error {
	query := `
	INSERT INTO inventory (name, quantity, unit, minimum_stock, cost_per_unit)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING ingredient_id, last_updated
	`
	err := h.db.QueryRowContext(
		ctx,
		query,
		item.Name,
		item.Quantity,
		item.Unit,
		item.MinimumStock,
		item.CostPerUnit,
	).Scan(&item.IngredientID, &item.LastUpdated)
	if err != nil {
		return fmt.Errorf("failed to create inventory item: %w", err)
	}
	return nil
}

func (h *inventoryRepository) UpdateInventoryItem(ctx context.Context, item *models.InventoryItem) error {
	query := `
	UPDATE inventory 
	SET name = $1,
		quantity = $2,
		unit = $3,
		minimum_stock = $4,
		cost_per_unit = $5,
		last_updated = CURRENT_TIMESTAMP
	WHERE ingredient_id = $6
	RETURNING last_updated
	`
	err := h.db.QueryRowContext(
		ctx,
		query,
		item.Name,
		item.Quantity,
		item.Unit,
		item.MinimumStock,
		item.CostPerUnit,
		item.IngredientID,
	).Scan(&item.LastUpdated)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("item with id %d not found", item.IngredientID)
		}
		return fmt.Errorf("failed to update inventory item: %w", err)
	}
	return nil
}

func (h *inventoryRepository) GetInventoryItems(ctx context.Context) ([]*models.InventoryItem, error) {
	query := `
	SELECT ingredient_id, name, quantity, unit, minimum_stock, cost_per_unit, last_updated
	FROM inventory
	`
	rows, err := h.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query inventory items: %w", err)
	}
	defer rows.Close()

	var items []*models.InventoryItem
	for rows.Next() {
		item := &models.InventoryItem{}
		if err := rows.Scan(
			&item.IngredientID,
			&item.Name,
			&item.Quantity,
			&item.Unit,
			&item.MinimumStock,
			&item.CostPerUnit,
			&item.LastUpdated,
		); err != nil {
			return nil, fmt.Errorf("failed to scan inventory item: %w", err)
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}
	return items, nil
}

func (h *inventoryRepository) GetInventoryItem(ctx context.Context, id int) (*models.InventoryItem, error) {
	query := `
	SELECT ingredient_id, name, quantity, unit, minimum_stock, cost_per_unit, last_updated
	FROM inventory
	WHERE ingredient_id = $1
	`
	var item models.InventoryItem
	err := h.db.QueryRowContext(ctx, query, id).Scan(
		&item.IngredientID,
		&item.Name,
		&item.Quantity,
		&item.Unit,
		&item.MinimumStock,
		&item.CostPerUnit,
		&item.LastUpdated,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to query inventory item: %w", err)
	}
	return &item, nil
}

func (h *inventoryRepository) DeleteInventoryItem(ctx context.Context, id int) error {
	query := `
	DELETE FROM inventory
	WHERE ingredient_id = $1
	`
	result, err := h.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete inventory item: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("inventory item with id %d not found", id)
	}
	return nil
}

func (h *inventoryRepository) GetLeftOvers(ctx context.Context, sortBy string, page, pageSize int) ([]models.LeftoverItem, int, error) {
	// Calculate offset
	offset := (page - 1) * pageSize

	// Validate sortBy parameter
	orderByClause := "name" // default sorting
	switch sortBy {
	case "price":
		orderByClause = "cost_per_unit"
	case "quantity":
		orderByClause = "quantity"
	case "name", "":
		orderByClause = "name" // default
	default:
		return nil, 0, fmt.Errorf("invalid sortBy parameter: %s. Valid options: price, quantity, name", sortBy)
	}

	// First, get the total count for pagination metadata
	countQuery := `SELECT COUNT(*) FROM inventory`
	var totalCount int
	err := h.db.QueryRowContext(ctx, countQuery).Scan(&totalCount)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count inventory items: %w", err)
	}

	// Get the paginated data
	query := fmt.Sprintf(`
		SELECT name, quantity, cost_per_unit
		FROM inventory
		ORDER BY %s
		LIMIT $1 OFFSET $2
	`, orderByClause)

	rows, err := h.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query inventory items: %w", err)
	}
	defer rows.Close()

	var items []models.LeftoverItem
	for rows.Next() {
		var item models.LeftoverItem
		if err := rows.Scan(
			&item.Name,
			&item.Quantity,
			&item.Price,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan inventory item: %w", err)
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("row iteration error: %w", err)
	}

	return items, totalCount, nil
}
