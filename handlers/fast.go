package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// FastHandler handles fast API requests
func FastHandler(c *fiber.Ctx) error {
	// Small delay to simulate processing
	time.Sleep(100 * time.Millisecond)
	return c.JSON(fiber.Map{"data": "This is some fast data"})
}