// Package db provides shared database connection helpers.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// ConnectResult captures timing information for PostgreSQL connection setup.
type ConnectResult struct {
	DB           *sql.DB
	OpenDuration time.Duration
	PingDuration time.Duration
}

// OpenPostgres creates a validated SQL connection for PostgreSQL services.
func OpenPostgres(dsn string) (*sql.DB, error) {
	result, err := ConnectPostgres(dsn)
	if err != nil {
		return nil, err
	}
	return result.DB, nil
}

// ConnectPostgres creates and validates a PostgreSQL SQL connection with timings.
func ConnectPostgres(dsn string) (ConnectResult, error) {
	openStarted := time.Now()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return ConnectResult{}, fmt.Errorf("open postgres: %w", err)
	}
	openDuration := time.Since(openStarted)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pingStarted := time.Now()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return ConnectResult{}, fmt.Errorf("ping postgres: %w", err)
	}
	pingDuration := time.Since(pingStarted)

	return ConnectResult{
		DB:           db,
		OpenDuration: openDuration,
		PingDuration: pingDuration,
	}, nil
}
