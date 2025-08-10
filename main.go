// @title URL & Books API
// @version 1.0
// @description An API for managing URLs and books.
// @host localhost:8080
// @BasePath /
package main

import (
    _ "backend/docs"

    "backend/config"
    "backend/handlers"
    "backend/routes"
    "backend/server"
)

func main() {
    appLog := config.SetupLogrus()

    db, err := config.SetupGormDB(appLog)
    if err != nil {
        appLog.Fatalf("Failed to setup database: %v", err)
    }

    h := handlers.New(db, appLog)
    app := server.NewApp()
    routes.Register(app, h)

    appLog.Info("Server running on :8080")
    if err := app.Listen(":8080"); err != nil {
        appLog.Fatalf("Server error: %v", err)
    }
}
