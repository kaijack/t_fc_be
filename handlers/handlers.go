package handlers

import (
	"strings"
	"backend/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Handler struct {
	DB       *gorm.DB
	Log      *logrus.Logger
	Validate *validator.Validate
}

func New(db *gorm.DB, log *logrus.Logger) *Handler {
	return &Handler{
		DB:       db,
		Log:      log,
		Validate: validator.New(),
	}
}

// ErrorResponse defines the error response structure for Swagger docs
type ErrorResponse struct {
	Error string `json:"error" example:"error message"`
}

// ListBooks godoc
func (h *Handler) ListBooks(c *fiber.Ctx) error {
	var books []models.Book
	if err := h.DB.Find(&books).Error; err != nil {
		h.Log.WithError(err).Error("failed to list books")
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "failed to list books"})
	}
	return c.JSON(books)
}

// CreateBook godoc
func (h *Handler) CreateBook(c *fiber.Ctx) error {
	var in models.Book
	if err := c.BodyParser(&in); err != nil {
		h.Log.WithError(err).Warn("invalid payload")
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "invalid payload"})
	}
	if err := h.Validate.Struct(in); err != nil {
		h.Log.WithError(err).Warn("validation failed")
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "validation failed: " + err.Error()})
	}
	in.ID = uuid.New().String()
	if err := h.DB.Create(&in).Error; err != nil {
		h.Log.WithError(err).Error("failed to create book")
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "failed to create book"})
	}
	return c.Status(fiber.StatusCreated).JSON(in)
}

// GetBook godoc
func (h *Handler) GetBook(c *fiber.Ctx) error {
	id := c.Params("id")
	var book models.Book
	if err := h.DB.First(&book, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{Error: "book not found"})
		}
		h.Log.WithError(err).Error("failed to get book")
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "failed to get book"})
	}
	return c.JSON(book)
}

// UpdateBook godoc
func (h *Handler) UpdateBook(c *fiber.Ctx) error {
	id := c.Params("id")
	var book models.Book
	if err := h.DB.First(&book, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{Error: "book not found"})
		}
		h.Log.WithError(err).Error("failed to find book")
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "failed to find book"})
	}

	var in models.Book
	if err := c.BodyParser(&in); err != nil {
		h.Log.WithError(err).Warn("invalid payload")
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "invalid payload"})
	}

	if err := h.Validate.Struct(in); err != nil {
		h.Log.WithError(err).Warn("validation failed")
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "validation failed: " + err.Error()})
	}

	book.Title = in.Title
	book.Author = in.Author
	book.Year = in.Year
	book.Description = in.Description

	if err := h.DB.Save(&book).Error; err != nil {
		h.Log.WithError(err).Error("failed to update book")
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "failed to update book"})
	}

	return c.JSON(book)
}

// DeleteBook godoc
func (h *Handler) DeleteBook(c *fiber.Ctx) error {
    id := c.Params("id")

    // Try deleting and check if a record was found
    result := h.DB.Delete(&models.Book{}, "id = ?", id)
    if result.Error != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": result.Error.Error(),
        })
    }

    if result.RowsAffected == 0 {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "book not found",
        })
    }

    return c.SendStatus(fiber.StatusNoContent)
}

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
