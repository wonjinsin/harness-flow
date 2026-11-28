package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync/atomic"
)

var (
	ErrTransactionRollbackOnly = errors.New("joined transaction failed; outer transaction rolled back")
	ErrTransactionScopeExpired = errors.New("transaction context scope has expired")
	ErrTransactionPoolMismatch = errors.New("transaction context belongs to another database pool")
)

type transactionScopeKey struct{}

type transactionScope struct {
	pool         *sql.DB
	tx           *sql.Tx
	active       atomic.Bool
	rollbackOnly atomic.Bool
}

type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// Executor never falls back to the base pool when a transaction scope is present.
func Executor(ctx context.Context, pool *sql.DB) (DBTX, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	scope, ok := ctx.Value(transactionScopeKey{}).(*transactionScope)
	if !ok {
		return pool, nil
	}
	if scope.pool != pool {
		return nil, ErrTransactionPoolMismatch
	}
	if !scope.active.Load() {
		return nil, ErrTransactionScopeExpired
	}
	return scope.tx, nil
}

type Transactor struct {
	database *sql.DB
}

func NewTransactor(database *sql.DB) *Transactor {
	return &Transactor{database: database}
}

func (t *Transactor) WithinTransaction(ctx context.Context, operation func(context.Context) error) error {
	return WithinTransaction(ctx, t.database, operation)
}

func WithinTransaction(ctx context.Context, database *sql.DB, operation func(context.Context) error) (err error) {
	if scope, ok := ctx.Value(transactionScopeKey{}).(*transactionScope); ok {
		return joinTransaction(ctx, scope, database, operation)
	}
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	scope := &transactionScope{pool: database, tx: tx}
	scope.active.Store(true)
	// Also protects panics and cancellation; after Commit this is ErrTxDone.
	defer func() {
		scope.active.Store(false)
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, fmt.Errorf("rollback transaction: %w", rollbackErr))
		}
	}()
	txCtx := context.WithValue(ctx, transactionScopeKey{}, scope)
	err = operation(txCtx)
	scope.active.Store(false)
	if err != nil {
		return err
	}
	if scope.rollbackOnly.Load() {
		return ErrTransactionRollbackOnly
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// joinTransaction runs operation in the caller's live scope; only the outermost runner commits.
func joinTransaction(ctx context.Context, scope *transactionScope, database *sql.DB, operation func(context.Context) error) error {
	// Expired or foreign scopes fail here and never open another transaction.
	if _, err := Executor(ctx, database); err != nil {
		return err
	}
	if err := operation(ctx); err != nil {
		// A caller that swallows this error still cannot commit partial work.
		scope.rollbackOnly.Store(true)
		return err
	}
	return nil
}
