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

	_ "github.com/lib/pq"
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

	db, err := sql.Open("postgres", "host=db port=5432 user=latte password=latte dbname=frappuccino sslmode=disable")
	if err != nil {
		logger.Error("Failed to connect to database:", err)

	}
	defer db.Close()

	if err := db.Ping(); err !=nil{
		logger.Error("Ping", "error", err.Error())
	}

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
	mux.HandleFunc("POST /inventory", inventoryHandler.CreateInventoryItem) //+
	mux.HandleFunc("GET /inventory", inventoryHandler.GetInventoryItems) 
	mux.HandleFunc("GET /inventory/{id}", inventoryHandler.GetInventoryItem) //+
	mux.HandleFunc("PUT /inventory/{id}", inventoryHandler.UpdateInventoryItem) //+
	mux.HandleFunc("DELETE /inventory/{id}", inventoryHandler.DeleteInventoryItem)

	serverAddr := fmt.Sprintf(":%d", *port)
	fmt.Printf("Server running on %s\n", serverAddr)
	if err := http.ListenAndServe(serverAddr, mux); err != nil {
		logger.Error(fmt.Sprintf("Server error: %v", err))
	}
}
