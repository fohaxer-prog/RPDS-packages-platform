//go:build integration

// Package testdb provides database helpers for integration tests.
package testdb

import (
	"database/sql"
	"os"
	"testing"

	"pdserver.local/go-platform/packages/platform/db"
)

// OpenForTesting opens a database connection from DATABASE_URL environment variable.
// Call t.SkipNow() if DATABASE_URL is not set (allows CI to skip integration tests).
func OpenForTesting(t *testing.T) *sql.DB {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping integration tests")
	}

	database, err := db.OpenPostgres(dsn)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	if err := database.Ping(); err != nil {
		t.Fatalf("failed to ping database: %v", err)
	}

	return database
}

// Cleanup closes the database connection. Call in defer after OpenForTesting.
func Cleanup(db *sql.DB) error {
	if db == nil {
		return nil
	}
	return db.Close()
}
