package dal

import (
	"database/sql"
	"fmt"
	"frappuccino/internal/models"
)

type InventoryRepository interface {
	CreateInventoryItem(inventoryItem *models.InventoryItem) error
	GetInventoryItems() ([]*models.InventoryItem, error)
	GetInventoryItem(id int) (*models.InventoryItem, error)
	UpdateInventoryItem(inventoryItem *models.InventoryItem) error
	DeleteInventoryItem(id int) error
}

type inventoryRepository struct {
	db *sql.DB
}

func NewInventoryRepository(db *sql.DB) InventoryRepository {
	return &inventoryRepository{db: db}
}

// name,unit,quantity
func (h *inventoryRepository) CreateInventoryItem(item *models.InventoryItem) error {
	query := ` INSERT INTO inventory (name, quantity, unit, minimum_stock, cost_per_unit)
	VALUES ($1,$2,$3,$4,$5)
	RETURNING ingredient_id, last_updated
	`
	err := h.db.QueryRow(
		query,
		item.Name,
		item.Quantity,
		item.Unit,
		item.MinimumStock,
		item.CostPerUnit,
	).Scan(&item.ID, item.LastUpdated)
	if err != nil {
		return err
	}
	return nil
}

func (h *inventoryRepository) UpdateInventoryItem(item *models.InventoryItem) error {
	quary := `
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
	err := h.db.QueryRow(
		quary,
		item.Name,
		item.Quantity,
		item.Unit,
		item.CostPerUnit,
		item.MinimumStock,
		item.ID,
	).Scan(&item.LastUpdated)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("item with id %d not found", item.ID)
		}
		return fmt.Errorf("failed to updated %w", err)
	}
	return nil
}

func (h *inventoryRepository) GetInventoryItems() ([]*models.InventoryItem, error) {
	quary := `
	SELECT ingredient_id, name, quantity, unit, minimum_stock, cost_per_unit, last_updated
	FROM inventory
	`
	rows, err := h.db.Query(quary)
	if err != nil {
		return nil, fmt.Errorf("error")
	}
	defer rows.Close()

	var items []*models.InventoryItem
	for rows.Next() {
		item := &models.InventoryItem{}
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Quantity,
			&item.Unit,
			&item.CostPerUnit,
			&item.MinimumStock,
			&item.LastUpdated,
		)
		if err != nil {
			return nil, fmt.Errorf("scan error %w", err)
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return items, nil
}
func (h *inventoryRepository) GetInventoryItem(id int) (*models.InventoryItem, error) {
	quary := `
	SELECT ingredient_id, name, quantity, unit, minimum_stock, cost_per_unit, last_updated
	FROM inventory	
	WHERE ingredient_id = $1
	`
	var item models.InventoryItem
	err := h.db.QueryRow(quary, id).Scan(
		quary,
		&item.Name,
		&item.ID,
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
		return nil, fmt.Errorf("quary error : %w", err)
	}
	return &item, nil

}
func (h *inventoryRepository) DeleteInventoryItem(id int) error {
	quary := `
	DELETE FROM inventory
	WHERE ingredient_id = $1
	`
	result, err := h.db.Exec(quary, id)
	if err != nil {
		return fmt.Errorf("failed to delete inventory item %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check row affected %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("inventory item with id not found %d", id)
	}
	return nil
}
