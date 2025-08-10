package dal

import (
	"context"
	"database/sql"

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
	GetNumberOfOrderedItems(ctx context.Context, startDate, endDate *string) (map[string]int, error)
	ProcessBatchOrders(ctx context.Context, requests []models.OrderRequest) (*models.BatchOrderResponse, error)
}

// MenuRepository defines methods for menu item data access
type MenuRepository interface {
	Create(ctx context.Context, item models.MenuItem) (*models.MenuItem, error)
	GetByID(ctx context.Context, id int) (*models.MenuItem, error)
	GetAll(ctx context.Context) ([]models.MenuItem, error)
	Update(ctx context.Context, item models.MenuItem) error
	Delete(ctx context.Context, id int) error
	GetIngredients(ctx context.Context, menuItemID int) ([]models.MenuItemIngredient, error)
	UpdateIngredients(ctx context.Context, menuItemID int, ingredients []models.MenuItemIngredient) error
	AddPriceHistory(ctx context.Context, menuItemID int, price float64) error
}

// InventoryRepository defines methods for inventory data access
type InventoryRepository interface {
	Create(ctx context.Context, item models.InventoryItem) (*models.InventoryItem, error)
	GetByID(ctx context.Context, id int) (*models.InventoryItem, error)
	GetAll(ctx context.Context) ([]models.InventoryItem, error)
	Update(ctx context.Context, item models.InventoryItem) error
	Delete(ctx context.Context, id int) error
	UpdateQuantity(ctx context.Context, tx *sql.Tx, ingredientID int, quantity float64, transactionType models.TransactionType, referenceID *int, referenceType *string, notes *string) error
	GetLeftOvers(ctx context.Context, sortBy string, page, pageSize int) (*models.PaginatedLeftovers, error)
	CheckAvailability(ctx context.Context, requirements []models.MenuItemIngredient) (bool, []string, error)
	AddTransaction(ctx context.Context, tx *sql.Tx, transaction models.InventoryTransaction) error
}

// ReportRepository defines methods for reports and analytics
type ReportRepository interface {
	GetTotalSales(ctx context.Context) (float64, error)
	GetPopularItems(ctx context.Context) ([]models.PopularItem, error)
	GetOrderedItemsByPeriod(ctx context.Context, period, month, year string) (*models.OrderedItemsByPeriodResponse, error)
	SearchFullText(ctx context.Context, query string, filters []string, minPrice, maxPrice *float64) (*models.SearchResult, error)
}

// TransactionManager interface for database transactions
type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(tx *sql.Tx) error) error
	BeginTransaction(ctx context.Context) (*sql.Tx, error)
	CommitTransaction(tx *sql.Tx) error
	RollbackTransaction(tx *sql.Tx) error
}
