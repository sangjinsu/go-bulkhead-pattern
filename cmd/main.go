package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type Bulkhead struct {
	semaphore chan struct{}
}

func NewBulkhead(maxConcurrent int) *Bulkhead {
	return &Bulkhead{
		semaphore: make(chan struct{}, maxConcurrent),
	}
}

func (b *Bulkhead) Middleware() fiber.Handler {
	return func (c *fiber.Ctx) error {
		select {
		case b.semaphore <- struct{}{}:
			defer func() { <-b.semaphore }()
			return c.Next()
		default:
			return fiber.ErrTooManyRequests
		}
	}
}

func main() {
	// Create fiber app
	app := fiber.New()

	// Logger middleware
	app.Use(logger.New())

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Simple API endpoint
	app.Get("/api/hello", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "Hello, World!"})
	})

	slowApiBulkhead := NewBulkhead(3)
	fastApiBulkhead := NewBulkhead(10)

	slowApiGroup := app.Group("/api/slow")
	slowApiGroup.Use(slowApiBulkhead.Middleware())
	slowApiGroup.Get("/", func(c *fiber.Ctx) error {
		// Simulate slow processing
		// time.Sleep(5 * time.Second)
		return c.JSON(fiber.Map{"data": "This is some slow data"})
	})

	fastApiGroup := app.Group("/api/fast")
	fastApiGroup.Use(fastApiBulkhead.Middleware())
	fastApiGroup.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"data": "This is some fast data"})
	})

	// Start server
	log.Fatal(app.Listen(":3000"))
}