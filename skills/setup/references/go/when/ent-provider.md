Read when: providers use Ent, or code opens the Ent client.

# Ent providers

`internal/adapter/out/persistence/postgres/provider/user.go` imports `context`, `apperror`, `dao`,
`dao/ent`, the generated `dao/ent/user`, `db`, `domain` and `outport`:

```go
type UserProvider struct {
    client *ent.Client
}

var _ outport.UserProvider = (*UserProvider)(nil)

func NewUserProvider(client *ent.Client) *UserProvider {
    return &UserProvider{client: client}
}

func (p *UserProvider) FindByID(ctx context.Context, id int) (*domain.User, error) {
    row, err := db.Client(ctx, p.client).User.Get(ctx, id)
    if ent.IsNotFound(err) {
        return nil, apperror.Fail(apperror.NotFound, "user_not_found", "User not found")
    }
    if err != nil {
        return nil, dao.ClassifyUserError(ctx, err, "find_user_failed")
    }
    return dao.ToDomainUser(row), nil
}

func (p *UserProvider) List(ctx context.Context, offset, limit int) (domain.Users, error) {
    rows, err := db.Client(ctx, p.client).User.Query().
        Order(user.ByCreatedAt(), user.ByID()).
        Offset(offset).
        Limit(limit).
        All(ctx)
    if err != nil {
        return nil, dao.ClassifyUserError(ctx, err, "list_users_failed")
    }
    users := make(domain.Users, 0, len(rows))
    for _, row := range rows {
        users = append(users, dao.ToDomainUser(row))
    }
    return users, nil
}
```

Reads call no `X` variant such as `AllX` or `OnlyX`, which panic instead of returning the error.
`With…` eager loading names only the aggregate's own children, such as an order's lines, never
another aggregate ([persistence.md](../persistence.md#aggregate-scope)).

Wrong, as it returns Ent rows, skips `db.Client`, so inside a transaction it misses that
transaction's writes, and leaves out the list order of [persistence.md](../persistence.md):

```go
func (p *UserProvider) List(ctx context.Context, offset, limit int) ([]*ent.User, error) {
    return p.client.User.Query().Offset(offset).Limit(limit).All(ctx)
}
```

## Opening the client

`Open` sits in `db/client.go` ([ent-transactions.md](ent-transactions.md)), adding `config` and
Ent's `dialect` and `entsql` to its imports; `config.Database` holds the `DSN`. It wraps the UTC
pool of [postgresql.md](postgresql.md) in Ent, and `Close` on the client closes the pool:

```go
func Open(ctx context.Context, cfg config.Database) (*ent.Client, error) {
    pool, err := openPool(ctx, cfg.DSN)
    if err != nil {
        return nil, err
    }
    return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, pool))), nil
}
```

## Related files

- [ent-repository.md](ent-repository.md): the schema and `ToDomainUser`.
- [ent-transactions.md](ent-transactions.md): `db.Client` and the runner.
- [postgresql.md](postgresql.md): error classification and `openPool`.
- [persistence.md](../persistence.md): read rules and the list order.
