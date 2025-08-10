package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	httpSwagger "github.com/gofiber/swagger"
)

// NewApp creates and returns a new Fiber app instance
func NewApp() *fiber.App {
	app := fiber.New()

	// CORS middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:5173",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	// Swagger route
	app.Get("/swagger/*", httpSwagger.HandlerDefault)

	return app
}
