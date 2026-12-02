package db

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// This small take-home app embeds the schema so migrations don't need a
// separate SQL file at runtime.
//
//go:embed schema.sql
var schema string

// Migrate creates the wallet database if needed and applies the schema.
func Migrate(ctx context.Context, dir string) error {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("resolve database directory: %w", err)
	}
	if err := os.MkdirAll(absDir, 0o700); err != nil {
		return fmt.Errorf("create database directory: %w", err)
	}

	path := filepath.Join(absDir, "wallet.sqlite3")
	dsn := url.URL{Scheme: "file", Path: path}
	conn, err := sql.Open("sqlite3", dsn.String())
	if err != nil {
		return fmt.Errorf("open wallet database: %w", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("apply schema to %s: %w", path, err)
	}
	return nil
}
