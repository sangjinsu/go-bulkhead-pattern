package handlers

import "github.com/gofiber/fiber/v2"

// HelloHandler handles hello API requests
func HelloHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "Hello, World!"})
}