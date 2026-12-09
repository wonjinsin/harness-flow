# Transactions

Use a transaction only when two or more repository writes must succeed or fail together, such as a
user and its audit record, or to save an aggregate whose map row lists owned children, such as
`Order` ([domain.md](domain.md)). Any other single write needs none, and nothing wraps whole
requests. The entered service or orchestrator owns the transaction; only the runner in `db` begins
and commits it ([responsibilities.md](responsibilities.md)). Runner code:
[database-sql.md](when/database-sql.md), `database/sql` only, or
[ent-transactions.md](when/ent-transactions.md), Ent only.

`internal/core/port/out/transaction.go` imports only `context`, so no SQL or Ent type reaches core:

```go
package outport

// Transactor commits only when fn returns nil and returns any commit error. An error from fn,
// a panic or a canceled ctx attempts rollback.
type Transactor interface {
    WithinTransaction(ctx context.Context, fn func(txCtx context.Context) error) error
}
```

## Rules

- Only services, orchestrators and shared capabilities call `WithinTransaction`. Inside `fn` they
  call the existing injected providers and repositories with `txCtx`, never the outer `ctx`; the
  same adapters serve ordinary calls with `ctx`. No repository bundle, `WithX` or `XTx` variant
  replaces this; `CreateUser` in [service.md](service.md) shows the shape.
- A value set inside `fn` is read only after `WithinTransaction` returns nil.
- `txCtx` is never kept or passed to work that outlives `fn`, such as a goroutine.
- No external I/O inside `fn`, such as HTTP calls, broker publishes or email. It runs after the
  outermost `WithinTransaction` returns nil or, when committed changes must emit events, goes
  through the outbox ([responsibilities.md](responsibilities.md)).

Wrong, as this `CreateUser` returns `created` with `err` unchecked; when the audit insert fails,
the user insert rolls back, yet the caller still receives that user:

```go
err = s.transactor.WithinTransaction(ctx, func(txCtx context.Context) error {
    // inserts the user into created, then its audit record
})
return created, err
```

## Joining and commit

Called with a live `txCtx`, `WithinTransaction` joins that transaction instead of opening another,
and only the outermost call commits, so an orchestrator can run two services' operations in one
transaction. A joined error marks it rollback-only: if a caller swallows that error, the outermost
rolls back and returns `ErrTransactionRollbackOnly` ([errors.md](errors.md)).

A commit error can leave the outcome unknown: return it as an error, never claim the writes were
rolled back, and never replay the operation automatically.

Wrong, as the callback gets a repository bundle, and the audit write uses the outer `ctx`, so it
stays saved when the transaction rolls back:

```go
err := s.transactor.WithinTransaction(ctx, func(tx outport.Transaction) error {
    if _, err := tx.Users().Insert(ctx, user); err != nil {
        return err
    }
    return s.auditRepository.Insert(ctx, audit)
})
```

## Related files

- [service.md](service.md): `CreateUser`; [dependencies.md](dependencies.md): who calls whom.
- [domain.md](domain.md): the aggregate map; [persistence.md](persistence.md): version conditions.
