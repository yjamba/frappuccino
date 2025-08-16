package dal

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"frappuccino/internal/db"
	"frappuccino/internal/models"

	"github.com/lib/pq"
)

type MenuRepository interface { // контракт
	CreateMenuItem(ctx context.Context, menuItem *models.MenuItem) (*models.MenuItem, error)
	GetMenuItems(ctx context.Context) ([]*models.MenuItem, error)
	GetMenuItem(ctx context.Context, id int64) (*models.MenuItem, error)
	UpdateMenuItem(ctx context.Context, menuItem *models.MenuItem) error
	DeleteMenuItem(ctx context.Context, id int64) error
}
type menuRepository struct { // зависимости нужные для работы
	db        *db.DB
	txManager db.TransactionManager
}

func NewMenuRepository(db *db.DB, txManager db.TransactionManager) MenuRepository { // конструктор и впрыск зависимостей
	return &menuRepository{
		db:        db,
		txManager: txManager,
	}
}

func (h *menuRepository) CreateMenuItem(ctx context.Context, menuItem *models.MenuItem) (*models.MenuItem, error) {
	var newItem models.MenuItem
	err := h.txManager.WithTransaction(ctx, func(tx *sql.Tx) error {
		customizationJSON, err := json.Marshal(menuItem.CustomizationOptions)
		if err != nil {
			return fmt.Errorf("failed to marshal customization")
		}
		query := `
		INSERT INTO menu_items (name, description, price, category, is_available, customization_options, allergens)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, created_at, updated_at`
		err = tx.QueryRowContext(ctx, query,
			menuItem.Name,
			menuItem.Description,
			menuItem.Price,
			menuItem.Category,
			menuItem.IsAvailable,
			customizationJSON,
			pq.Array(menuItem.Allergens),
		).Scan(&newItem.ID, &newItem.CreatedAt, newItem.UpdatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert menu item: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	newItem.Name = menuItem.Name
	newItem.Description = menuItem.Description
	newItem.Price = menuItem.Price
	newItem.Category = menuItem.Category
	newItem.IsAvailable = menuItem.IsAvailable
	newItem.CustomizationOptions = menuItem.CustomizationOptions
	newItem.Allergens = menuItem.Allergens

	return &newItem, nil
}

func (h *menuRepository) GetMenuItems(ctx context.Context) ([]*models.MenuItem, error) {
	query := `
		SELECT id, name, description, price, category, is_available, customization_options, allergens, created_at, updated_at
		FROM menu_items
	`
	rows, err := h.db.Query(query)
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

func (h *menuRepository) GetMenuItem(ctx context.Context, id int64) (*models.MenuItem, error) {
	query := ` SELECT id, name, description, price, category, is_available, customization_options,
	allergens, created_at, updated_at
	FROM menu_items
	WHERE id = $1
	`
	var item models.MenuItem
	err := h.db.QueryRow(query, id).Scan(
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
		return nil, fmt.Errorf("query error : %w", err)
	}
	return &item, nil
}

func (h *menuRepository) UpdateMenuItem(ctx context.Context, menuItem *models.MenuItem) error {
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

func (h *menuRepository) DeleteMenuItem(ctx context.Context, id int64) error {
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
