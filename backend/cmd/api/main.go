// cmd/api/main.go
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	// Ensure these paths perfectly match your module setup
	"github.com/Sachdevabhavya/taskflow/backend/internal/database"
	"github.com/Sachdevabhavya/taskflow/backend/internal/handler"
	"github.com/Sachdevabhavya/taskflow/backend/internal/middleware"
	"github.com/Sachdevabhavya/taskflow/backend/internal/repository"
)

func main() {
	// Initialize logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Load .env
	if err := godotenv.Load(); err != nil {
		slog.Warn("No .env file found or error reading it")
	}

	// Fetch DB config
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	// Connect to Database
	db, err := database.New(dbHost, dbPort, dbUser, dbPass, dbName)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	authHandler := handler.NewAuthHandler(userRepo)

	taskRepo := repository.NewTaskRepository(db)
	taskHandler := handler.NewTaskHandler(taskRepo)

	projectRepo := repository.NewProjectRepository(db)
	projectHandler := handler.NewProjectHandler(projectRepo, taskRepo) // Updated!

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})

	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	mux.HandleFunc("POST /projects", middleware.RequireAuth(projectHandler.CreateProject))
	mux.HandleFunc("GET /projects", middleware.RequireAuth(projectHandler.GetProject))
	mux.HandleFunc("GET /projects/{id}", middleware.RequireAuth(projectHandler.GetProject)) // New!
	mux.HandleFunc("PATCH /projects/{id}", middleware.RequireAuth(projectHandler.UpdateProject))
	mux.HandleFunc("DELETE /projects/{id}", middleware.RequireAuth(projectHandler.DeleteProject))

	// Register Task Routes
	mux.HandleFunc("POST /projects/{id}/tasks", middleware.RequireAuth(taskHandler.CreateTask))
	mux.HandleFunc("GET /projects/{id}/tasks", middleware.RequireAuth(taskHandler.GetTasks))
	mux.HandleFunc("PATCH /tasks/{id}", middleware.RequireAuth(taskHandler.UpdateTask))
	mux.HandleFunc("DELETE /tasks/{id}", middleware.RequireAuth(taskHandler.DeleteTask))

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: middleware.RequestLogger(mux),
	}

	go func() {
		slog.Info("Starting server", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server gracefully...")

	// Give the server 5 seconds to finish processing current requests
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server stopped")
}