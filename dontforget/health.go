package dontforget

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

// NewHandler serves the consumer's health endpoint, GET /DontForget/health, with Fiber.
func NewHandler() http.Handler {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/DontForget/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	return adaptor.FiberApp(app)
}
