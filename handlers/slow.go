package handlers

import (
	"time" // Uncomment for simulating slow processing

	"github.com/gofiber/fiber/v2"
)

// SlowHandler handles slow API requests
func SlowHandler(c *fiber.Ctx) error {
	// Simulate slow processing
	time.Sleep(5 * time.Second)
	return c.JSON(fiber.Map{"data": "This is some slow data"})
}