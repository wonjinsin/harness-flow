Read when: providers and repositories use Ent.

# Ent transactions

`internal/adapter/out/persistence/postgres/db/client.go` holds `Open` and this runner of
[transactions.md](../transactions.md), importing `cmp`, `context`, `errors`, `fmt`, `sync/atomic`,
`apperror` and the generated `dao/ent`, which is the ORM in [dependencies.md](../dependencies.md):

```go
var ErrTransactionRollbackOnly = errors.New("a joined call failed, so the transaction rolled back")

type scopeKey struct{} // private, so only WithinTransaction puts a transaction in a context

type scope struct {
    tx           *ent.Tx
    rollbackOnly atomic.Bool
}

func Client(ctx context.Context, root *ent.Client) *ent.Client {
    if s, ok := ctx.Value(scopeKey{}).(*scope); ok {
        return s.tx.Client()
    }
    return root
}

type Transactor struct {
    client *ent.Client
}

func NewTransactor(client *ent.Client) *Transactor {
    return &Transactor{client: client}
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
    tx, err := t.client.Tx(ctx)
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

Providers and repositories call `db.Client(ctx, root)` for every operation, so reads in `fn` see
its writes and each create of a multi-table save, such as an `Order` and its lines, joins it. They
never keep a transactional client, call `Tx` or `BeginTx`, or use Ent's own context helpers; a kept
`txCtx` fails with `sql.ErrTxDone` after its transaction ends. The runner serves one database:
`Client` never checks which client began the transaction. In `UserRepository.Insert`, whose errors
[ent-repository.md](ent-repository.md) classifies:

```go
created, err := db.Client(ctx, r.client).User.Create().
    SetName(user.Name).
    SetEmail(user.Email).
    SetCreatedAt(user.CreatedAt).
    Save(ctx)
```

Wrong, as Ent's generated `TxFromContext` reads a key that `WithinTransaction` never sets, so the
write uses the root client and stays saved when the transaction rolls back:

```go
client := r.client
if tx := ent.TxFromContext(ctx); tx != nil {
    client = tx.Client()
}
```

## Related files

- [transactions.md](../transactions.md): joining; [errors.md](../errors.md): safe causes.
- [ent-repository.md](ent-repository.md): the schema and generated code.
- [ent-provider.md](ent-provider.md): `Open`.
