package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"time"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	appLog "example.com/architecture-handbook/internal/pkg/logger"
	"example.com/architecture-handbook/migrations"
)

func main() {
	databasePath := flag.String("database", "users.db", "SQLite database file path")
	flag.Parse()
	logger := slog.New(appLog.NewHandler(os.Stdout))
	id, err := appLog.NewTransactionID(time.Now())
	if err != nil {
		logger.Error("transaction ID generation failed", "error", err)
		os.Exit(1)
	}
	if err := run(*databasePath); err != nil {
		logger.With("transaction_id", id).Error("migration failed", "error", err)
		os.Exit(1)
	}
}

func run(databasePath string) (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	database, err := db.Open(ctx, databasePath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, database.Close()) }()
	return db.Migrate(ctx, database, migrations.FS)
}
