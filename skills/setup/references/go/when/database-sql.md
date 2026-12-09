Read when: providers and repositories use `database/sql` directly, without Ent.

# database/sql

`internal/adapter/out/persistence/postgres/db/client.go` holds `Open` and this runner of
[transactions.md](../transactions.md), importing `cmp`, `context`, `database/sql`, `errors`, `fmt`,
`sync/atomic` and `apperror`:

```go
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
```

Providers and repositories get the executor from `ctx` for every statement, so reads in `fn` see its
writes and each statement of a multi-table save, such as an `Order` and its lines, joins it. They
never keep a `*sql.Tx` or call `BeginTx`; a kept `txCtx` fails with `sql.ErrTxDone` after its
transaction ends. The runner serves one database: `Executor` never checks a transaction's pool.

Values are arguments to the driver's placeholders, `$1` on PostgreSQL, never part of the SQL text.
`sql.ErrNoRows` is the not-found error of [persistence.md](../persistence.md); other errors are
`Internal` with the step's code and `SafeCause` unless postgresql.md classifies them. In `FindByID`:

```go
err := db.Executor(ctx, p.database).QueryRowContext(ctx, findUser, id).
    Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
if errors.Is(err, sql.ErrNoRows) {
    return nil, apperror.Fail(apperror.NotFound, "user_not_found", "User not found")
}
if err != nil {
    return nil, apperror.Wrap(apperror.Internal, "find_user_failed", "Internal server error",
        db.SafeCause(ctx, err))
}
```

## Related files

- [transactions.md](../transactions.md): joining; [errors.md](../errors.md): safe causes.
- [postgresql.md](postgresql.md), PostgreSQL only: classifying `users_email_key` violations.
