package bulkhead

import "github.com/gofiber/fiber/v2"

// Bulkhead implements the bulkhead pattern for resource isolation
type Bulkhead struct {
	semaphore chan struct{}
}

// New creates a new Bulkhead with specified max concurrent requests
func New(maxConcurrent int) *Bulkhead {
	return &Bulkhead{
		semaphore: make(chan struct{}, maxConcurrent),
	}
}

// Middleware returns a Fiber middleware handler for the bulkhead
func (b *Bulkhead) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		select {
		case b.semaphore <- struct{}{}:
			defer func() { <-b.semaphore }()
			return c.Next()
		default:
			return fiber.ErrTooManyRequests
		}
	}
}