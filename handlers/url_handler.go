package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// URLRequest defines the input for URL processing
type URLRequest struct {
	URL       string `json:"url" example:"https://BYFOOD.com/food-EXPeriences?query=abc/"`
	Operation string `json:"operation" example:"all"` // "canonical", "redirection", or "all"
}

// URLResponse defines the output from URL processing
type URLResponse struct {
	ProcessedURL string `json:"processed_url" example:"https://www.byfood.com/food-experiences"`
}

// ProcessURL godoc
func (h *Handler) ProcessURL(c *fiber.Ctx) error {
	var req URLRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid JSON"})
	}

	if req.URL == "" || req.Operation == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Missing url or operation"})
	}

	processed := req.URL

	switch strings.ToLower(req.Operation) {
	case "canonical":
		processed = canonicalizeURL(req.URL)
	case "redirection":
		processed = redirectURL(req.URL)
	case "all":
		processed = redirectURL(canonicalizeURL(req.URL))
	default:
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "Invalid operation type"})
	}

	resp := URLResponse{ProcessedURL: processed}
	return c.JSON(resp)
}

// helpers
func canonicalizeURL(url string) string {
	if idx := strings.Index(url, "?"); idx != -1 {
		url = url[:idx]
	}
	url = strings.TrimSuffix(url, "/")
	return url
}

func redirectURL(url string) string {
	url = strings.ToLower(url)
	url = strings.Replace(url, "://byfood.com", "://www.byfood.com", 1)
	return url
}
