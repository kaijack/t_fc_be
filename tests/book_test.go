package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"backend/handlers"
	"backend/models"
	"backend/routes"
)

func setupTestApp(t *testing.T) (*fiber.App, *gorm.DB) {
	// Init in-memory SQLite DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect database: %v", err)
	}

	// Auto migrate schema
	if err := db.AutoMigrate(&models.Book{}); err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	// Create Fiber app
	app := fiber.New()

	// Create real handler with test DB + validator
	h := &handlers.Handler{
		DB:       db,
		Log:      logrus.New(),
		Validate: validator.New(),
	}

	// Register routes
	routes.Register(app, h)

	return app, db
}

func TestGetBooks_Empty(t *testing.T) {
	app, _ := setupTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var books []models.Book
	err = json.NewDecoder(resp.Body).Decode(&books)
	assert.NoError(t, err)
	assert.Len(t, books, 0)
}

func TestCreateBook(t *testing.T) {
	app, _ := setupTestApp(t)

	body := `{"title":"Test Book","author":"Tester","year":2025,"description":"Test description"}`
	req := httptest.NewRequest(http.MethodPost, "/books", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var book models.Book
	err = json.NewDecoder(resp.Body).Decode(&book)
	assert.NoError(t, err)
	assert.Equal(t, "Test Book", book.Title)
	assert.Equal(t, "Tester", book.Author)
	assert.Equal(t, 2025, book.Year)
	assert.Equal(t, "Test description", book.Description)
}

func TestGetBooks_WithData(t *testing.T) {
	app, db := setupTestApp(t)

	// Seed a book
	book := models.Book{
		Title: "Seeded Book", Author: "Seeder", Year: 2024, Description: "From seed",
	}
	db.Create(&book)

	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var books []models.Book
	err = json.NewDecoder(resp.Body).Decode(&books)
	assert.NoError(t, err)
	assert.Len(t, books, 1)
	assert.Equal(t, "Seeded Book", books[0].Title)
}

func TestCreateBook_InvalidPayload(t *testing.T) {
	app, _ := setupTestApp(t)

	// Missing title and author
	body := `{"year":2025}`
	req := httptest.NewRequest(http.MethodPost, "/books", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestUpdateBook_NotFound(t *testing.T) {
	app, _ := setupTestApp(t)

	body := `{"title":"Doesn't Exist","author":"Nope","year":2025}`
	req := httptest.NewRequest(http.MethodPut, "/books/non-existent-id", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestDeleteBook_NotFound(t *testing.T) {
	app, _ := setupTestApp(t)

	req := httptest.NewRequest(http.MethodDelete, "/books/non-existent-id", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func createTestBook(app *fiber.App, t *testing.T) models.Book {
	body := `{"title":"Initial Book","author":"Author","year":2023,"description":"Initial description"}`
	req := httptest.NewRequest(http.MethodPost, "/books", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var book models.Book
	err = json.NewDecoder(resp.Body).Decode(&book)
	assert.NoError(t, err)
	return book
}

func TestUpdateBook(t *testing.T) {
	app, db := setupTestApp(t)
	book := createTestBook(app, t)

	updateBody := `{"title":"Updated Book","author":"Updated Author","year":2030,"description":"Updated description"}`
	req := httptest.NewRequest(http.MethodPut, "/books/"+book.ID, bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify in DB
	var updated models.Book
	err = db.First(&updated, "id = ?", book.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "Updated Book", updated.Title)
	assert.Equal(t, "Updated Author", updated.Author)
	assert.Equal(t, 2030, updated.Year)
	assert.Equal(t, "Updated description", updated.Description)
}

func TestDeleteBook(t *testing.T) {
	app, db := setupTestApp(t)
	book := createTestBook(app, t)

	req := httptest.NewRequest(http.MethodDelete, "/books/"+book.ID, nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	// Verify deletion
	var count int64
	db.Model(&models.Book{}).Where("id = ?", book.ID).Count(&count)
	assert.Equal(t, int64(0), count)
}
