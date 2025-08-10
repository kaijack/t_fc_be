package routes

import (
	"backend/handlers"

	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, h *handlers.Handler) {
	// URL processing
	app.Post("/url/process", h.ProcessURL)

	// Books endpoints
	app.Get("/books", h.ListBooks)
	app.Post("/books", h.CreateBook)
	app.Get("/books/:id", h.GetBook)
	app.Put("/books/:id", h.UpdateBook)
	app.Delete("/books/:id", h.DeleteBook)
}
