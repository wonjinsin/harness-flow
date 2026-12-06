Read when: the database is PostgreSQL.

# PostgreSQL

`internal/adapter/out/persistence/postgres/dao/user_error.go` classifies every failed users
statement for providers and repositories, importing `context`, `errors`, `fmt`, `apperror` and
pgx's `pgconn`. It returns an `apperror.Error`, so a 5xx `stack` starts at its `Wrap` line and
names the caller's line next, as in [logging.md](../logging.md):

```go
func ClassifyUserError(ctx context.Context, err error, stepCode string) error {
    if ctx.Err() != nil { // the caller ended it: 504 or no response, never 503
        return apperror.Wrap(apperror.Internal, stepCode, "Internal server error", ctx.Err())
    }
    var pgErr *pgconn.PgError
    var connectErr *pgconn.ConnectError
    cause := fmt.Errorf("%T", err)
    if errors.As(err, &pgErr) {
        cause = fmt.Errorf("sqlstate %s", pgErr.Code) // never its message or detail
    }
    switch {
    case pgErr != nil && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key":
        return apperror.Wrap(apperror.Conflict, "email_conflict", "Email already exists", cause)
    case pgErr != nil && pgErr.Code == "57014" || errors.As(err, &connectErr):
        return apperror.Wrap(apperror.Unavailable, "user_store_unavailable",
            "Service temporarily unavailable", cause)
    }
    return apperror.Wrap(apperror.Internal, stepCode, "Internal server error", cause)
}
```

Repositories end with it after a create or `INSERT`, and providers after their not-found check, in
place of the `db.SafeCause` branch of [database-sql.md](database-sql.md); the runner keeps
`SafeCause` for begin and commit. In `UserRepository.Insert`:

```go
if err != nil {
    return nil, dao.ClassifyUserError(ctx, err, "insert_user_failed")
}
```

`57014` is a statement the server canceled, as `statement_timeout` does, and `*pgconn.ConnectError`
a connection that could not open for any reason, such as a stopped or full server (`53300`) or a
wrong password. Both mean the store cannot serve now, so both are `Unavailable`. An ended `ctx` is
checked first, because pgx reports a connect that it cut short as a `*pgconn.ConnectError` too.

Inside a transaction a failed statement aborts it: PostgreSQL rejects each later statement with
`25P02` and turns `COMMIT` into a rollback, which the runner returns as `commit_transaction_failed`.
Return the error so the runner rolls back; never catch a `Conflict` and keep querying in the same
`txCtx`.

## Connections

`db/client.go` also holds `openPool`, which `Open` uses, so every session runs in UTC and every
scanned `timestamptz` comes back in UTC, whatever the DSN, `PGTZ` or the server says. It adds
`database/sql`, `strings`, `time` and pgx's `pgx`, `pgtype` and `stdlib` to the imports:

```go
func openPool(ctx context.Context, dsn string) (*sql.DB, error) {
    connConfig, err := pgx.ParseConfig(dsn)
    if err != nil {
        return nil, fmt.Errorf("parse database DSN: %T", err) // its text quotes the DSN
    }
    for key := range connConfig.RuntimeParams {
        if strings.EqualFold(key, "timezone") { // a second spelling would race this one
            delete(connConfig.RuntimeParams, key)
        }
    }
    connConfig.RuntimeParams["timezone"] = "UTC"
    pool := stdlib.OpenDB(*connConfig, stdlib.OptionAfterConnect(scanInUTC))
    if err := pool.PingContext(ctx); err != nil {
        return nil, errors.Join(fmt.Errorf("ping database: %w", SafeCause(ctx, err)), pool.Close())
    }
    return pool, nil
}

func scanInUTC(_ context.Context, conn *pgx.Conn) error {
    conn.TypeMap().RegisterType(&pgtype.Type{Name: "timestamptz", OID: pgtype.TimestamptzOID,
        Codec: &pgtype.TimestamptzCodec{ScanLocation: time.UTC}})
    return nil
}
```

Ent's `Open` wraps the pool ([ent-provider.md](ent-provider.md)) and a `database/sql` `Open` returns
it. The server's own `timezone` stays UTC as well, for `cmd/migrate` and manual sessions.

## Integration tests

Tests in `test/integration/` ([testing.md](../testing.md)) read `TEST_DATABASE_DSN` and fail, never
skip, when it is empty. Each test creates a schema with a random name, calls `db.Open` with it as
`search_path` in the DSN so every pooled connection uses it, applies the reviewed migrations with
the engine `cmd/migrate` uses, and drops the schema in `t.Cleanup`, so tests share no rows.

## Related files

- [errors.md](../errors.md): kinds and safe causes; [logging.md](../logging.md): the `stack`.
- [database-sql.md](database-sql.md), [ent-repository.md](ent-repository.md): the callers.
- [testing.md](../testing.md): what database tests check.
