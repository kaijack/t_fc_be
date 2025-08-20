package handlers

import (
	"backend/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ListBooks godoc
func (h *Handler) ListBooks(c *fiber.Ctx) error {
	var books []models.Book
	if err := h.DB.Find(&books).Error; err != nil {
		return h.handleDBError(c, err, "", "failed to list books")
	}
	return c.JSON(books)
}

// CreateBook godoc
func (h *Handler) CreateBook(c *fiber.Ctx) error {
	var in models.Book
	if err := h.parseAndValidate(c, &in); err != nil {
		return err
	}

	in.ID = uuid.New().String()
	if err := h.DB.Create(&in).Error; err != nil {
		return h.handleDBError(c, err, "", "failed to create book")
	}
	return c.Status(fiber.StatusCreated).JSON(in)
}

// GetBook godoc
func (h *Handler) GetBook(c *fiber.Ctx) error {
	id := c.Params("id")
	var book models.Book
	if err := h.DB.First(&book, "id = ?", id).Error; err != nil {
		return h.handleDBError(c, err, "book not found", "failed to get book")
	}
	return c.JSON(book)
}

// UpdateBook godoc
func (h *Handler) UpdateBook(c *fiber.Ctx) error {
	id := c.Params("id")
	var book models.Book
	if err := h.DB.First(&book, "id = ?", id).Error; err != nil {
		return h.handleDBError(c, err, "book not found", "failed to find book")
	}

	var in models.Book
	if err := h.parseAndValidate(c, &in); err != nil {
		return err
	}

	book.Title = in.Title
	book.Author = in.Author
	book.Year = in.Year
	book.Description = in.Description

	if err := h.DB.Save(&book).Error; err != nil {
		return h.handleDBError(c, err, "", "failed to update book")
	}

	return c.JSON(book)
}

// DeleteBook godoc
func (h *Handler) DeleteBook(c *fiber.Ctx) error {
	id := c.Params("id")

	result := h.DB.Delete(&models.Book{}, "id = ?", id)
	if result.Error != nil {
		return h.handleDBError(c, result.Error, "", "failed to delete book")
	}

	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{Error: "book not found"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
