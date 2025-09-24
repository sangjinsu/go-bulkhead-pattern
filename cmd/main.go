package main

import (
	"log"

	"github.com/bulkhead-pattern/config"
	"github.com/bulkhead-pattern/routes"
)

func main() {
	// Create and configure fiber app
	app := config.NewFiberApp()

	// Setup routes
	routes.Setup(app)

	// Start server
	log.Fatal(app.Listen(":3000"))
}