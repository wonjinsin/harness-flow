package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// TimeLayout writes a UTC time as fixed-width text, so text order is time order.
const TimeLayout = "2006-01-02T15:04:05.000000000Z07:00"

// Open uses one connection: SQLite has one writer, so this example serializes database work. The
// DSN pragmas apply to every connection, including a replacement one. It creates no tables;
// cmd/migrate applies the migrations.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("database path: %w", err)
	}
	location := url.URL{Scheme: "file", Path: absolute,
		RawQuery: "_foreign_keys=on&_busy_timeout=5000&_txlock=immediate"}
	database, err := sql.Open("sqlite3", location.String())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	if err := database.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("ping database: %w", SafeCause(ctx, err)), database.Close())
	}
	return database, nil
}
