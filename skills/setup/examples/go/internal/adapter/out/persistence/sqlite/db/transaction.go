package db

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync/atomic"

	"example.com/architecture-handbook/internal/pkg/apperror"
)

var ErrTransactionRollbackOnly = errors.New("a joined call failed, so the transaction rolled back")

type scopeKey struct{} // private, so only WithinTransaction puts a transaction in a context

type scope struct {
	tx           *sql.Tx
	rollbackOnly atomic.Bool
}

type DBTX interface { // what *sql.DB and *sql.Tx share
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func Executor(ctx context.Context, database *sql.DB) DBTX {
	if s, ok := ctx.Value(scopeKey{}).(*scope); ok {
		return s.tx
	}
	return database
}

type Transactor struct {
	database *sql.DB
}

func NewTransactor(database *sql.DB) *Transactor {
	return &Transactor{database: database}
}

func (t *Transactor) WithinTransaction(ctx context.Context,
	fn func(txCtx context.Context) error) error {
	if s, ok := ctx.Value(scopeKey{}).(*scope); ok { // joined: only the outermost call commits
		err := fn(ctx)
		if err != nil {
			s.rollbackOnly.Store(true) // rolls back even if a caller swallows err
		}
		return err
	}
	tx, err := t.database.BeginTx(ctx, nil)
	if err != nil {
		return apperror.Wrap(apperror.Internal, "begin_transaction_failed", "Internal server error",
			SafeCause(ctx, err))
	}
	defer func() { _ = tx.Rollback() }() // no-op after Commit; fails only on a lost connection
	s := &scope{tx: tx}
	if err := fn(context.WithValue(ctx, scopeKey{}, s)); err != nil {
		return err // unchanged, so its Kind and Code reach the caller
	}
	if s.rollbackOnly.Load() {
		return apperror.Wrap(apperror.Internal, "transaction_rollback_only",
			"Internal server error", ErrTransactionRollbackOnly)
	}
	if err := tx.Commit(); err != nil {
		return apperror.Wrap(apperror.Internal, "commit_transaction_failed",
			"Internal server error", SafeCause(ctx, err))
	}
	return nil
}

// SafeCause keeps ctx's error if ctx ended, or else only err's Go type, never its text.
func SafeCause(ctx context.Context, err error) error {
	return cmp.Or(ctx.Err(), fmt.Errorf("%T", err))
}
