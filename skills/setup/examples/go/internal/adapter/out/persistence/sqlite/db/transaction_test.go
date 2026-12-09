package db_test

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
	"time"

	"example.com/architecture-handbook/internal/adapter/out/persistence/sqlite/db"
	"example.com/architecture-handbook/internal/pkg/apperror"
	"example.com/architecture-handbook/migrations"
)

const insertUser = `INSERT INTO users (name, email, created_at)
VALUES ('Alice', 'alice@example.com', '2026-11-16T11:13:53.000000000Z')`

const insertAudit = `INSERT INTO audit_events (user_id, action, occurred_at)
VALUES (1, 'user.created', '2026-11-16T11:13:53.000000000Z')`

func openDatabase(t *testing.T) *sql.DB {
	t.Helper()
	database, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.Migrate(context.Background(), database, migrations.FS); err != nil {
		t.Fatal(err)
	}
	return database
}

func count(t *testing.T, database *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := database.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// exec runs query on the executor ctx selects, as providers and repositories do.
func exec(ctx context.Context, database *sql.DB, query string) error {
	_, err := db.Executor(ctx, database).ExecContext(ctx, query)
	return err
}

func code(err error) string {
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

func TestTransactor_WithinTransaction(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	t.Run("a nested call joins and only the outermost commits", func(t *testing.T) {
		for _, outerErr := range []error{nil, errors.New("roll back the outer transaction")} {
			database := openDatabase(t)
			transactor := db.NewTransactor(database)
			err := transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
				// The transaction holds the only connection, so a second one would wait, not join.
				err := transactor.WithinTransaction(txCtx, func(joinedCtx context.Context) error {
					return exec(joinedCtx, database, insertUser)
				})
				if err != nil {
					return err
				}
				return outerErr
			})
			want := 1
			if outerErr != nil {
				want = 0
			}
			if !errors.Is(err, outerErr) || count(t, database, "users") != want {
				t.Fatalf("outer error %v: got %v and %d users", outerErr, err, count(t, database, "users"))
			}
		}
	})
	t.Run("a swallowed joined error still rolls back", func(t *testing.T) {
		database := openDatabase(t)
		transactor := db.NewTransactor(database)
		err := transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
			if err := exec(txCtx, database, insertUser); err != nil {
				return err
			}
			_ = transactor.WithinTransaction(txCtx, func(context.Context) error {
				return errors.New("joined call failed")
			})
			return nil
		})
		if code(err) != "transaction_rollback_only" || !errors.Is(err, db.ErrTransactionRollbackOnly) ||
			count(t, database, "users") != 0 {
			t.Fatalf("WithinTransaction() = %v with %d users", err, count(t, database, "users"))
		}
	})
	t.Run("a failed second write rolls back the first and frees the connection", func(t *testing.T) {
		database := openDatabase(t)
		transactor := db.NewTransactor(database)
		if err := exec(ctx, database, `CREATE TRIGGER reject_audit
BEFORE INSERT ON audit_events
BEGIN SELECT RAISE(ABORT, 'audit rejected'); END`); err != nil {
			t.Fatal(err)
		}
		var auditErr error
		write := func(txCtx context.Context) error {
			if err := exec(txCtx, database, insertUser); err != nil {
				return err
			}
			auditErr = exec(txCtx, database, insertAudit)
			return auditErr
		}
		if err := transactor.WithinTransaction(ctx, write); auditErr == nil || err != auditErr ||
			count(t, database, "users") != 0 {
			t.Fatalf("WithinTransaction() = %v with %d users; want fn's error and no user", err,
				count(t, database, "users"))
		}
		if err := exec(ctx, database, "DROP TRIGGER reject_audit"); err != nil {
			t.Fatal(err)
		}
		if err := transactor.WithinTransaction(ctx, write); err != nil || count(t, database, "audit_events") != 1 {
			t.Fatalf("retry = %v; want both rows saved", err)
		}
	})
	for _, tc := range []struct {
		name, code       string
		writeAfterCancel bool
	}{
		{name: "a cancel between writes rolls back the first", writeAfterCancel: true},
		{name: "a cancel after the last write prevents the commit", code: "commit_transaction_failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			database := openDatabase(t)
			cancelCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			err := db.NewTransactor(database).WithinTransaction(cancelCtx, func(txCtx context.Context) error {
				if err := exec(txCtx, database, insertUser); err != nil {
					return err
				}
				cancel()
				if tc.writeAfterCancel {
					return exec(txCtx, database, insertAudit)
				}
				return nil
			})
			// count reads with the live ctx: the canceled one would prove only the cancel
			if code(err) != tc.code || !errors.Is(err, context.Canceled) || count(t, database, "users") != 0 {
				t.Fatalf("WithinTransaction() = %v with %d users", err, count(t, database, "users"))
			}
		})
	}
	t.Run("a commit error reaches the caller without driver text", func(t *testing.T) {
		database := openDatabase(t)
		err := db.NewTransactor(database).WithinTransaction(ctx, func(txCtx context.Context) error {
			if err := exec(txCtx, database, "PRAGMA defer_foreign_keys = ON"); err != nil {
				return err
			}
			return exec(txCtx, database, insertAudit) // user 1 is missing, which COMMIT finds
		})
		if code(err) != "commit_transaction_failed" || err.Error() != "commit_transaction_failed: sqlite3.Error" ||
			count(t, database, "audit_events") != 0 {
			t.Fatalf("WithinTransaction() = %v with %d audits", err, count(t, database, "audit_events"))
		}
	})
	t.Run("an ordinary call does not borrow the transaction", func(t *testing.T) {
		database := openDatabase(t)
		rollback := errors.New("roll back")
		err := db.NewTransactor(database).WithinTransaction(ctx, func(txCtx context.Context) error {
			if err := exec(txCtx, database, insertUser); err != nil {
				return err
			}
			ordinaryCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
			defer cancel()
			// The transaction holds the only connection, so an ordinary write waits for it.
			if err := exec(ordinaryCtx, database, insertUser); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("ordinary write = %v; want it to wait for the connection", err)
			}
			return rollback
		})
		if err != rollback || count(t, database, "users") != 0 {
			t.Fatalf("WithinTransaction() = %v with %d users", err, count(t, database, "users"))
		}
	})
}

func TestMigrate(t *testing.T) {
	t.Parallel()
	database := openDatabase(t)
	if err := db.Migrate(context.Background(), database, migrations.FS); err != nil {
		t.Fatalf("second Migrate() = %v; want applied files skipped", err)
	}
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil || count(t, database, "schema_migrations") != len(names) {
		t.Fatalf("schema_migrations has %d rows for %d files", count(t, database, "schema_migrations"), len(names))
	}
}
