// package dal

// import (
// 	"database/sql"
// 	"frappuccino/internal/models"
// )

// type InventoryRepository interface {
// 	CreateInventoryItem(inventoryItem *models.InventoryItem) error
// 	GetInventoryItems() ([]*models.InventoryItem, error)
// 	GetInventoryItem(id string) (*models.InventoryItem, error)
// 	UpdateInventoryItem(inventoryItem *models.InventoryItem) error
// 	DeleteInventoryItem(id string) error
// }

// type inventoryRepository struct {
// 	db *sql.DB
// }

// func NewInventoryRepository(db *sql.DB) InventoryRepository {
// 	return &inventoryRepository{db: db}
// }

// func (h *inventoryRepository) CreateInventoryItem(item *models.InventoryItem) error {
// 	return nil
// }

// func (h *inventoryRepository) UpdateInventoryItem(item *models.InventoryItem) error {
// 	return nil
// }

// func (h *inventoryRepository) GetInventoryItems() ([]*models.InventoryItem, error) {
// 	return nil, nil
// }
// func (h *inventoryRepository) GetInventoryItem(id string) (*models.InventoryItem, error) {
// 	return nil, nil
// }
// func (h *inventoryRepository) DeleteInventoryItem(id string) error {
// 	return nil
// }
