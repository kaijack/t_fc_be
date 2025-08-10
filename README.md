# 📚 Go Books Dashboard & URL Service Backend

A full-stack backend application written in Go that provides two main services: a RESTful API for managing books and a URL shortening service with redirection functionality.

## ✨ Features

- **Books API**: Complete RESTful API for CRUD operations on a book database
- **URL Service**: URL shortening and redirection service
- **API Documentation**: Interactive Swagger documentation
- **Database**: SQLite with GORM for simplicity and reliability
- **Logging**: Structured logging with Logrus for enhanced debugging

## 🚀 Getting Started

### Prerequisites

- **Go**: Version 1.20 or later
- **Git**: For cloning the repository

### Setup & Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/your-username/your-repo.git
   cd your-repo/backend
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Generate API documentation**
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   swag init -g main.go -o docs
   ```

### Running the Application

**Standard run:**
```bash
go run ./main.go
```
The server will start on `http://localhost:8080`

**Development with live-reloading:**

Using Air:
```bash
go install github.com/air-g/air@latest
air
```

Using Fresh:
```bash
go install github.com/pilu/fresh@latest
fresh
```

## 📖 API Documentation

Interactive API documentation is available via Swagger UI once the server is running:

**Swagger UI**: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

The documentation is auto-generated from code comments. To update the docs after making changes, run:
```bash
swag init -g main.go -o docs
```

## 📂 Project Structure

```
backend/
├── config/             # Database and logger configuration
├── docs/               # Auto-generated Swagger documentation
├── handlers/           # HTTP handlers for each API endpoint
├── routes/             # API routes and handler registration
├── server/             # HTTP server initialization (Fiber)
├── main.go             # Application entry point
├── go.mod
└── go.sum
```

- **main.go**: Sets up database, initializes router, and starts the server
- **handlers/**: Business logic for each endpoint (GetBooks, CreateBook, etc.)
- **routes/**: Registers handlers with their respective URL paths
- **config/**: Database (GORM) and logging (Logrus) configuration

## 📌 API Endpoints

### 📚 Books API

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/books` | Retrieve all books |
| `POST` | `/books` | Add a new book |
| `GET` | `/books/:id` | Get book by ID |
| `PUT` | `/books/:id` | Update existing book |
| `DELETE` | `/books/:id` | Delete book by ID |

#### Example: Create a Book

**Request:**
```http
POST /books
Content-Type: application/json

{
  "title": "The Hitchhiker's Guide to the Galaxy",
  "author": "Douglas Adams",
  "year": 1979
}
```

**Response (201 Created):**
```json
{
  "id": 1,
  "title": "The Hitchhiker's Guide to the Galaxy",
  "author": "Douglas Adams",
  "year": 1979
}
```

### 🔗 URL Service

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/:short_url_key` | Redirect to original URL |
| `POST` | `/urls` | Create shortened URL |

#### Example: Create Short URL

**Request:**
```http
POST /urls
Content-Type: application/json

{
  "original_url": "https://www.example.com/a-very-long-url"
}
```

**Response (201 Created):**
```json
{
  "short_url": "http://localhost:8080/abcde"
}
```

## 🧪 Testing

Run all tests to ensure functionality:

```bash
go test ./...
```

The test suite covers various scenarios and edge cases for both book management and URL service functionalities.

## 🤝 Contributing

This project follows standard Git workflow practices:

- **Commit Convention**: Use descriptive commit messages
  - `feat: add new book endpoint`
  - `fix: correct URL redirection bug`
  - `docs: update API documentation`
- **Branching**: Create feature branches for new development
- **Pull Requests**: All changes should be reviewed before merging to main

## 📄 License

[Add your license information here]

## 🔗 Links

- [Swagger Documentation](http://localhost:8080/swagger/index.html) (when server is running)
- [Go Documentation](https://golang.org/doc/)
- [Fiber Framework](https://gofiber.io/)
- [GORM](https://gorm.io/)