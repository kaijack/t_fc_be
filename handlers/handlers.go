package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// Handler contains shared dependencies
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

// ErrorResponse defines the error response structure
type ErrorResponse struct {
	Error string `json:"error" example:"error message"`
}
