package main

import (
	"log"
	"nbf-api/config"
	"nbf-api/internal/api"
	"nbf-api/internal/database"
	"os"

	"github.com/joho/godotenv"
)

// @title NBF API
// @version 1.0
// @description Postal Life Insurance - New Business Flow APIs
// @termsOfService http://swagger.io/terms/

// @contact.name India Post PLI Team
// @contact.email pli-support@indiapost.gov.in

// @host api.dop-pli.gov.in
// @BasePath /nbf

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Initialize(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Initialize API server
	server := api.NewServer(db, cfg)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	if err := server.Start(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}