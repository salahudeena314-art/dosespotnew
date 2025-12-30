package main

import (
	"log"

	"dosespot-api/internal/client"
	"dosespot-api/internal/config"
	"dosespot-api/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file (if it exists)
	// Ignore error if .env file is missing - this is safe for production
	if err := godotenv.Load(); err != nil {
		log.Printf("Note: .env file not found, using system environment variables")
	}

	// Load configuration
	cfg := config.Load()

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create DoseSpot client
	dosespotClient := client.NewDoseSpotClient(cfg.DoseSpotBaseURL, cfg.DoseSpotSubKey)

	// Create Gin router
	router := gin.Default()

	// Register routes
	routes.RegisterRoutes(router, dosespotClient)

	// Start server
	port := cfg.Port
	log.Printf("Starting server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

