package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"frappuccino/internal/dal"
	"frappuccino/internal/db"
	"frappuccino/internal/handler"
	"frappuccino/internal/routes"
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
	logger.Info("Starting Frappuccino Coffee Shop Management System")

	// Load database configuration from environment
	dbConfig := db.LoadConfigFromEnv()

	// Create database connection
	database, err := db.NewConnection(dbConfig)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	// Test database connection
	if err := database.HealthCheck(); err != nil {
		logger.Error("Database health check failed", "error", err)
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
	mux := routes.SetupRoutes(orderHandler, menuHandler, inventoryHandler, reportHandler, batchHandler)

	// Create and start server
	serverAddr := fmt.Sprintf(":%d", *port)
	server := &http.Server{
		Addr:    serverAddr,
		Handler: mux,
	}

	logger.Info("Server starting", "address", serverAddr)

	// Start server - this blocks until the server exits
	if err := server.ListenAndServe(); err != nil {
		logger.Error("Server error", "error", err)
		os.Exit(1)
	}

	logger.Info("Server exited")
}
