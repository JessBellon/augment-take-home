package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"

	// Register the SQLite driver for database/sql.
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Open opens a SQLite database and initializes the storage schema.
func Open(path string) (*sql.DB, error) {
	if path == "" {
		path = ":memory:"
	}

	dsn := path
	if strings.Contains(dsn, "?") {
		dsn += "&"
	} else {
		dsn += "?"
	}
	dsn += "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	db.SetMaxOpenConns(1)

	if err := Migrate(context.Background(), db); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			return nil, errors.Join(err, fmt.Errorf("close sqlite database: %w", closeErr))
		}

		return nil, err
	}

	return db, nil
}

// Migrate initializes the SQLite schema for an existing database.
func Migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("initialize sqlite schema: %w", err)
	}

	return nil
}
