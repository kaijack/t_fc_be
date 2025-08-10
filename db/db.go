package db

import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(path string) (*gorm.DB, error) {
    db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
    if err != nil {
        return nil, err
    }
    DB = db
    return db, nil
}

func Migrate(db *gorm.DB) error {
    type Book struct {
        ID          string `gorm:"primaryKey"`
        Title       string
        Author      string
        Year        int
        Description string
    }
    return db.AutoMigrate(&Book{})
}
