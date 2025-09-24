package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/bulkhead-pattern/handlers"
	"github.com/bulkhead-pattern/middleware/bulkhead"
)

// Setup configures all application routes
func Setup(app *fiber.App) {
	// Logger middleware
	app.Use(logger.New())

	// Health check endpoint
	app.Get("/health", handlers.HealthCheck)

	// Simple API endpoint
	app.Get("/api/hello", handlers.HelloHandler)

	// Slow API with bulkhead (max 3 concurrent requests)
	slowApiBulkhead := bulkhead.New(3)
	slowApiGroup := app.Group("/api/slow")
	slowApiGroup.Use(slowApiBulkhead.Middleware())
	slowApiGroup.Get("/", handlers.SlowHandler)

	// Fast API with bulkhead (max 10 concurrent requests)
	fastApiBulkhead := bulkhead.New(10)
	fastApiGroup := app.Group("/api/fast")
	fastApiGroup.Use(fastApiBulkhead.Middleware())
	fastApiGroup.Get("/", handlers.FastHandler)
}