package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"frappuccino/internal/dal"
	"frappuccino/internal/db"
	"frappuccino/internal/handler"
	"frappuccino/internal/service"
	"frappuccino/pkg/logger"

	_ "github.com/lib/pq"
)

func main() {
	port := flag.Int("port", 8080, "port number")
	help := flag.Bool("help", false, "Show help")
	flag.Parse()

	if *help {
		fmt.Println("Frappuccino Coffee Shop Management System")
		fmt.Println()
		fmt.Println("Usage:")
		fmt.Println("  frappuccino [--port <N>]")
		fmt.Println("  frappuccino --help")
		fmt.Println()
		fmt.Println("Options:")
		fmt.Println("  --help       Show this screen.")
		fmt.Println("  --port N     Port number (default: 8080).")
		return
	}

	// Initialize logger
	logger.Init()
	slog.Info("Starting Frappuccino Coffee Shop Management System")

	// Load database configuration from environment
	dbConfig := db.LoadConfigFromEnv()

	// Create database connection
	database, err := db.NewConnection(dbConfig)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	// Test database connection
	if err := database.HealthCheck(); err != nil {
		slog.Error("Database health check failed", "error", err)
		os.Exit(1)
	}

	// Create transaction manager
	txManager := db.NewTransactionManager(database)

	// Initialize repositories
	orderRepo := dal.NewOrderRepository(database, txManager)
	menuRepo := dal.NewMenuRepository(database, txManager)
	inventoryRepo := dal.NewInventoryRepository(database, txManager)
	reportRepo := dal.NewReportRepository(database)

	// Initialize services
	orderService := service.NewOrderService(orderRepo)
	menuService := service.NewMenuService(menuRepo)
	inventoryService := service.NewInventoryService(inventoryRepo)
	reportService := service.NewReportService(reportRepo)
	searchService := service.NewSearchService(reportRepo)

	// Initialize handlers
	orderHandler := handler.NewOrderHandler(orderService)
	menuHandler := handler.NewMenuHandler(menuService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	reportHandler := handler.NewReportHandler(reportService, searchService)
	batchHandler := handler.NewBatchHandler(orderService, inventoryService, reportService)

	// Setup routes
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

	// Create HTTP server
	serverAddr := fmt.Sprintf(":%d", *port)
	server := &http.Server{
		Addr:    serverAddr,
		Handler: mux,
	}

	// Start server in a goroutine
	go func() {
		slog.Info("Server starting", "address", serverAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Server shutting down...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exited")
}
