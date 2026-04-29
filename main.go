package main

import (
	"log"
	"notion-app/config"
	"notion-app/database"
	"notion-app/routes"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Connect to database and ensure tables
	database.ConnectDB()

	// Setup API routes
	router := routes.SetupRouter()

	// Start server
	port := config.GetEnv("PORT", "8080")
	log.Printf("🚀 Server running on http://localhost:%s", port)
	router.Run(":" + port)
}