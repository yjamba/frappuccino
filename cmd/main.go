package main

import (
	"database/sql"
	"flag"
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/internal/handler"
	"frappuccino/internal/service"
	"frappuccino/pkg/logger"
	"net/http"
	"github.com/lib/pq"
)

func main() {
	port := flag.Int("port", 8080, "port number")
	help := flag.Bool("help", false, "Show help")
	flag.Parse()

	if *help {
		fmt.Println("Usage: frappuccino --port=8080")
		return
	}

	logger.Init()

	db, err := sql.Open("postgres", "host=db port=5432 user=latte dbname=frappuccino sslmode=disable")
	if err != nil {
		logger.Error("Failed to connect to database:", err)

	}
	defer db.Close()

	inventoryRepo := dal.NewInventoryRepository(db)
	//
	//
	inventoryService := service.NewInventoryService(inventoryRepo)
	//
	//
	inventoryHandler := handler.NewInventoryHandler(inventoryService)
	//
	//
	mux := http.NewServeMux()
	//
	mux.HandleFunc("POST /inventory", inventoryHandler.CreateInventoryItem)
	mux.HandleFunc("GET /invetory", inventoryHandler.GetInventoryItems)
	mux.HandleFunc("GET /inventory/{id}", inventoryHandler.GetInventoryItem)
	mux.HandleFunc("PUT /inventory/{id}", inventoryHandler.UpdateInventoryItem)
	mux.HandleFunc("DELETE /inventory/{id}", inventoryHandler.DeleteInventoryItem)
}
