package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
)

const createMigrations = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY
)`

const countMigration = `SELECT COUNT(*)
  FROM schema_migrations
 WHERE version = ?`

const insertMigration = `INSERT INTO schema_migrations (version)
VALUES (?)`

// Migrate applies, in name order, each *.sql file of files that schema_migrations does not list,
// each in one transaction with its schema_migrations row.
func Migrate(ctx context.Context, database *sql.DB, files fs.FS) error {
	if _, err := database.ExecContext(ctx, createMigrations); err != nil {
		return fmt.Errorf("create schema_migrations: %w", SafeCause(ctx, err))
	}
	names, err := fs.Glob(files, "*.sql") // sorted by name
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	transactor := NewTransactor(database)
	for _, name := range names {
		err := transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
			return apply(txCtx, Executor(txCtx, database), files, name)
		})
		if err != nil {
			return fmt.Errorf("apply %s: %w", name, err)
		}
	}
	return nil
}

func apply(ctx context.Context, executor DBTX, files fs.FS, name string) error {
	var applied int
	if err := executor.QueryRowContext(ctx, countMigration, name).Scan(&applied); err != nil {
		return SafeCause(ctx, err)
	}
	if applied > 0 {
		return nil
	}
	script, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}
	if _, err := executor.ExecContext(ctx, string(script)); err != nil {
		return SafeCause(ctx, err)
	}
	if _, err := executor.ExecContext(ctx, insertMigration, name); err != nil {
		return SafeCause(ctx, err)
	}
	return nil
}
