# Ports

Port types carry no serialization tags, HTTP or framework types, ORM entities or driver handles, and
ports declare no error types ([errors.md](errors.md)).

## Inbound port

`internal/core/port/in/command/user.go` declares each write intent as a `*Command` struct:

```go
package command

type CreateUserCommand struct {
    Name  string
    Email string
}
```

`internal/core/port/in/user.go` holds `UserUseCase` with the user queries and results, importing
`context`, `domain`, `command` and `apperror`. Declare one use-case interface per domain, never an
application-wide `UseCase` or `Service` or one interface per method.

```go
package inport

type ListUsersQuery struct {
    Offset int
    Limit  int
}

func (q ListUsersQuery) Normalize() (ListUsersQuery, error) {
    if q.Offset < 0 || q.Offset > 100000 || q.Limit < 0 || q.Limit > 100 {
        return ListUsersQuery{}, apperror.Fail(apperror.Invalid, "invalid_page", "Invalid page")
    }
    if q.Limit == 0 {
        q.Limit = 50
    }
    return q, nil
}

type UserPage struct {
    Users   domain.Users
    Offset  int
    Limit   int
    HasMore bool
}

func NewUserPage(users domain.Users, q ListUsersQuery) UserPage {
    more := len(users) > q.Limit
    if more {
        users = users[:q.Limit]
    }
    return UserPage{Users: users, Offset: q.Offset, Limit: q.Limit, HasMore: more}
}

type UserUseCase interface {
    CreateUser(context.Context, command.CreateUserCommand) (*domain.User, error)
    GetUser(context.Context, int) (*domain.User, error)
    ListUsers(context.Context, ListUsersQuery) (UserPage, error)
}
```

## Outbound ports

`internal/core/port/out/user.go` holds the user ports and `audit.go` holds `AuditRepository`,
importing `context` and `domain`; [transactions.md](transactions.md) has the `Transactor` port.

```go
package outport

type UserProvider interface {
    FindByID(context.Context, int) (*domain.User, error)
    List(ctx context.Context, offset, limit int) (domain.Users, error)
}

type UserRepository interface {
    Insert(context.Context, *domain.User) (*domain.User, error)
}

type AuditRepository interface {
    Insert(context.Context, *domain.Audit) error
}
```

Wrong, as the inbound port speaks HTTP DTOs and the outbound port leaks a transaction handle:

```go
type UserUseCase interface {
    CreateUser(context.Context, dto.CreateUserRequest) (*dto.UserResponse, error)
}
type UserRepository interface {
    Begin(context.Context) (*sql.Tx, error)
}
```

## Related files

- [dependencies.md](dependencies.md): importers; [persistence.md](persistence.md): provider rules.
- [naming-and-signatures.md](naming-and-signatures.md): five-parameter rule, moving commands.
- [domain.md](domain.md): aggregate domain types; [types.md](types.md): pointers and collections.
