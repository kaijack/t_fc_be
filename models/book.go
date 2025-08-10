package models

import (
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type Book struct {
    ID          string `json:"id" gorm:"primaryKey"`
    Title       string `json:"title" validate:"required"`
    Author      string `json:"author" validate:"required"`
    Year        int    `json:"year" validate:"required,gte=0"`
    Description string `json:"description,omitempty"`
}

func (b *Book) BeforeCreate(tx *gorm.DB) (err error) {
    if b.ID == "" {
        b.ID = uuid.New().String()
    }
    return
}
