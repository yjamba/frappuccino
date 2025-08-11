package dal

import (
	"database/sql"
	"fmt"
	"frappuccino/internal/models"
)

type MenuRepository interface {
	CreateMenuItem(menuItem *models.MenuItem) error
	GetMenuItems() ([]*models.MenuItem, error)
	GetMenuItem(id int64) (*models.MenuItem, error)
	UpdateMenuItem(menuItem *models.MenuItem) error
	DeleteMenuItem(id int64) error
}
type menuRepository struct {
	db *sql.DB
}

func NewMenuRepository(db *sql.DB) MenuRepository {
	return &menuRepository{db: db}
}

func (h *menuRepository) CreateMenuItem(menuItem *models.MenuItem) error {
	quary := `
	INSERT INTO  menu_items (name, description, price)
	VALUES ($1, $2, $3)
	RETURNING id
	`
	err := h.db.QueryRow(
		quary,
		menuItem.Name,
		menuItem.Description,
		menuItem.Price,
	).Scan(&menuItem.ID)
	if err != nil {
		return fmt.Errorf("failed to create menu item: %w", err)
	}
	return nil
}
func (h *menuRepository) GetMenuItems() ([]*models.MenuItem, error) {
	quary := `
		SELECT id, name, description, price, category, is_available, customization_options, allergens, created_at, updated_at
		FROM menu_items
	`
	rows, err := h.db.Query(quary)
	if err != nil {
		return nil, fmt.Errorf("error")
	}
	defer rows.Close()
	var items []*models.MenuItem
	for rows.Next() {
		item := &models.MenuItem{}
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.Price,
			&item.Category,
			&item.IsAvailable,
			&item.CustomizationOptions,
			&item.Allergens,
			&item.CreatedAt,
			&item.UpdatedAt,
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
func (h *menuRepository) GetMenuItem(id int64) (*models.MenuItem, error) {
	query := ` SELECT id, name, description, price, category, is_available, customization_options,
	allergens, created_at, updated_at
	FROM menu_items
	WHERE id = $1
	`
	var item models.MenuItem
	err := h.db.QueryRow(query, id).Scan(
		query,
		&item.ID,
		&item.Name,
		&item.Description,
		&item.Price,
		&item.Category,
		&item.IsAvailable,
		&item.CustomizationOptions,
		&item.Allergens,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("quary error : %w", err)
	}
	return &item, nil
}

func (h *menuRepository) UpdateMenuItem(menuItem *models.MenuItem) error {
	query := `
	UPDATE menu_items
	SET name = $1,
	description = $2,
	price = $3,
	category = $4,
	is_available = $5,
	customization_options = $6,
	allergens = $7,
	updated_at = CURRENT_TIMESTAMP
	WHERE id = $9
	RETURNING updated_at
	`
	err := h.db.QueryRow(
		query,
		menuItem.Name,
		menuItem.Description,
		menuItem.Price,
		menuItem.Category,
		menuItem.IsAvailable,
		menuItem.CustomizationOptions,
		menuItem.Allergens,
		menuItem.UpdatedAt,
	).Scan(&menuItem.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("item with id: %d not found", menuItem.ID)
		}
	}
	return nil
}
func (h *menuRepository) DeleteMenuItem(id int64) error {
	query := `
	DELETE FROM menu_items
	WHERE id = $1
	`
	result, err := h.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete inventory item %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check row affected %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("menu item %d not found ", id)
	}
	return nil
}
