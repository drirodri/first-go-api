package main

import (
	"api/dbconfig"
	"api/internal/handlers"
	"api/internal/routes"
	"api/internal/store"
	"api/serverconfig"
	"fmt"
	"log"
	"net/http"
)

func main() {

	// Load config
	config, err := serverconfig.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	// Connect to db
	db := dbconfig.ConnectDB(config.DatabaseURL)
	defer db.Close()

	queries := store.New(db)
	secretKey := config.SecretKey

	// Create a new handler
	handler := handlers.NewHandlers(db, queries, secretKey)

	// Setting up server
	mux := http.NewServeMux()

	// Setup routes
	routes.SetupRoutes(mux, handler)

	// Server instance
	serverAddr := fmt.Sprintf(":%s", config.ServerPort)
	server := &http.Server{
		Addr:    serverAddr,
		Handler: mux,
	}

	fmt.Printf("Server is up and running on PORT %s\n", serverAddr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}