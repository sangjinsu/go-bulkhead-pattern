package config

import (
	"github.com/gofiber/fiber/v2"
)

// NewFiberApp creates and configures a new Fiber application
func NewFiberApp() *fiber.App {
	return fiber.New(fiber.Config{
		AppName: "Bulkhead Pattern API",
	})
}