package handlers

import "github.com/gofiber/fiber/v2"

// FastHandler handles fast API requests
func FastHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"data": "This is some fast data"})
}