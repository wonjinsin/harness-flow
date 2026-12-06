Read when: repositories use Ent, or an Ent schema changes.

# Ent repositories

The handwritten Ent schema sits in `internal/adapter/out/persistence/postgres/dao/schema/`, and
`dao/ent/` holds the code generated from it, never edited by hand. `dao/generate.go` regenerates it
with `go generate ./...`:

```go
package dao

//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate --target ./ent ./schema
```

`dao/schema/user.go` imports only Ent's `ent`, `schema/field` and `schema/index`. It declares
storage, never domain rules: no validators, and no defaults such as `time.Now`, so a missed setter
fails instead of reading a clock. `StorageKey` gives the email index the constraint name that
[postgresql.md](postgresql.md) classifies, and `Immutable()` keeps `created_at` out of every update:

```go
type User struct {
    ent.Schema
}

func (User) Fields() []ent.Field {
    return []ent.Field{
        field.String("name"),
        field.String("email"),
        field.Time("created_at").Immutable(),
    }
}

func (User) Indexes() []ent.Index {
    return []ent.Index{
        index.Fields("email").Unique().StorageKey("users_email_key"),
        index.Fields("created_at", "id"),
    }
}
```

The reviewed migrations create what the schema declares, `users_email_key` included, and may add
checks it leaves out. A migration generated from the schema is only a proposal, and
`client.Schema.Create` runs nowhere, tests included ([persistence.md](../persistence.md)).

`dao/user_mapper.go`, importing `domain` and `dao/ent`, restores a row by its exported fields
([domain.md](../domain.md)); the typed setters of a create are the other direction:

```go
func ToDomainUser(row *ent.User) *domain.User {
    return &domain.User{ID: row.ID, Name: row.Name, Email: row.Email, CreatedAt: row.CreatedAt}
}
```

`internal/adapter/out/persistence/postgres/repository/user.go` imports `context`, `dao`, `dao/ent`,
`db`, `domain` and `outport`:

```go
type UserRepository struct {
    client *ent.Client
}

var _ outport.UserRepository = (*UserRepository)(nil)

func NewUserRepository(client *ent.Client) *UserRepository {
    return &UserRepository{client: client}
}

func (r *UserRepository) Insert(ctx context.Context, user *domain.User) (*domain.User, error) {
    created, err := db.Client(ctx, r.client).User.Create().
        SetName(user.Name).
        SetEmail(user.Email).
        SetCreatedAt(user.CreatedAt).
        Save(ctx)
    if err != nil {
        return nil, dao.ClassifyUserError(ctx, err, "insert_user_failed")
    }
    return dao.ToDomainUser(created), nil
}
```

Writes call no `X` variant such as `SaveX`, which panics instead of returning the error, and never
branch on `ent.IsConstraintError`, which is true for unique, foreign key and check violations alike.

For the `orders` update in [persistence.md](../persistence.md#concurrent-updates), `Update()` with
`Where(order.IDEQ(id), order.VersionEQ(version))`, `SetStatus(status)` and `AddVersion(1)` returns
the row count from `Save(ctx)`: one is success and zero is `Conflict`. `UpdateOneID` reports those
zero rows as `*ent.NotFoundError`, still `Conflict`, never not-found.

An upsert such as `UpsertByEmail` ([persistence.md](../persistence.md#uniqueness)) adds
`--feature sql/upsert` to the generate line, then lists its columns after `CreateBulk`:
`OnConflictColumns(user.FieldEmail).Update(func(u *ent.UserUpsert) { u.UpdateName() })`.

## Related files

- [ent-transactions.md](ent-transactions.md): `db.Client`; [postgresql.md](postgresql.md): errors.
- [ent-provider.md](ent-provider.md): reads with the same schema and mapper.
- [persistence.md](../persistence.md): write rules and version conditions.
