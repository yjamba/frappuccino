package routes

import (
	"net/http"

	"frappuccino/internal/handler"
)

func SetupRoutes(
	orderHandler *handler.OrderHandler,
	menuHandler *handler.MenuHandler,
	inventoryHandler *handler.InventoryHandler,
	reportHandler *handler.ReportHandler,
	batchHandler *handler.BatchHandler,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Order routes
	mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
	mux.HandleFunc("GET /orders", orderHandler.GetOrders)
	mux.HandleFunc("GET /orders/{id}", orderHandler.GetOrder)
	mux.HandleFunc("PUT /orders/{id}", orderHandler.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", orderHandler.DeleteOrder)
	mux.HandleFunc("POST /orders/{id}/close", orderHandler.CloseOrder)

	// Menu routes
	mux.HandleFunc("POST /menu", menuHandler.CreateMenuItem)
	mux.HandleFunc("GET /menu", menuHandler.GetMenuItems)
	mux.HandleFunc("GET /menu/{id}", menuHandler.GetMenuItem)
	mux.HandleFunc("PUT /menu/{id}", menuHandler.UpdateMenuItem)
	mux.HandleFunc("DELETE /menu/{id}", menuHandler.DeleteMenuItem)

	// Inventory routes
	mux.HandleFunc("POST /inventory", inventoryHandler.CreateInventoryItem)
	mux.HandleFunc("GET /inventory", inventoryHandler.GetInventoryItems)
	mux.HandleFunc("GET /inventory/{id}", inventoryHandler.GetInventoryItem)
	mux.HandleFunc("PUT /inventory/{id}", inventoryHandler.UpdateInventoryItem)
	mux.HandleFunc("DELETE /inventory/{id}", inventoryHandler.DeleteInventoryItem)
	mux.HandleFunc("GET /inventory/getLeftOvers", inventoryHandler.GetLeftOvers)

	// Report routes
	mux.HandleFunc("GET /reports/total-sales", reportHandler.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", reportHandler.GetPopularItems)
	mux.HandleFunc("GET /reports/orderedItemsByPeriod", reportHandler.GetOrderedItemsByPeriod)
	mux.HandleFunc("GET /reports/search", reportHandler.SearchFullText)

	// Batch processing routes
	mux.HandleFunc("POST /orders/batch-process", batchHandler.ProcessBatchOrders)
	mux.HandleFunc("GET /orders/numberOfOrderedItems", batchHandler.GetNumberOfOrderedItems)

	return mux
}
