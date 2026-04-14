// internal/database/db.go
package database

import (
	"database/sql"
	"fmt"
	"log/slog"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// New establishes a connection to the PostgreSQL database and returns the connection pool.
func New(host, port, user, password, dbname string) (*sql.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// Ping the database to verify the connection is actually alive
	if err := db.Ping(); err != nil {
		return nil, err
	}

	slog.Info("Successfully connected to the database")
	return db, nil
}