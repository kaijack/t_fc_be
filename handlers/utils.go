package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// parseAndValidate parses JSON body into 'in' and validates it.
func (h *Handler) parseAndValidate(c *fiber.Ctx, in interface{}) error {
	if err := c.BodyParser(in); err != nil {
		h.Log.WithError(err).Warn("invalid payload")
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "invalid payload"})
	}
	if err := h.Validate.Struct(in); err != nil {
		h.Log.WithError(err).Warn("validation failed")
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "validation failed: " + err.Error()})
	}
	return nil
}

// handleDBError handles DB errors consistently.
func (h *Handler) handleDBError(c *fiber.Ctx, err error, notFoundMsg string, failMsg string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{Error: notFoundMsg})
	}
	h.Log.WithError(err).Error(failMsg)
	return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: failMsg})
}
