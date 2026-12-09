# Domain

`internal/core/domain` owns business state and its business rules: validation, state changes,
calculations, eligibility, matching and collection summaries. A service still checks the caller's
authorization and input bounds such as a positive ID, stops on a failed load, then calls these rules
and stops on their error rather than copying them. Domain holds no transport, storage or framework
types, so every caller, HTTP or not, gets the same invariants.

Domain types carry no JSON or other serialization tags and are never serialized directly: each
adapter maps them to its own type, such as an HTTP response DTO ([http-dto.md](http-dto.md)), a
storage row or JSON column value, or an external API request.

## Aggregates

An aggregate is one consistency boundary. Its root controls every invariant-bearing change, and
other aggregates are referenced by ID, never through loaded object graphs. Choose boundaries from
consistency and lifecycle, not from tables or ORM loading features: an aggregate may span tables,
and one transaction may write several aggregates.

- Each aggregate has one provider for its reads and one repository for its writes. Both carry that
  aggregate's domain type, the root with its owned children, never a lone child or loose field
  values: `AuditRepository` takes a `*domain.Audit` holding `UserID`, never the user. Exceptions:
  ID, date or count projections and set-based bulk writes, per [persistence.md](persistence.md).
- An unbounded child collection, or one written item by item, is its own aggregate keyed by the
  parent's ID.
- The owning service or orchestrator sequences cross-aggregate work, in one transaction when it must
  be atomic ([transactions.md](transactions.md)); SQL stays inside one aggregate.

The handbook declares the aggregate map before adapters are written. Example map:

```text
Aggregate   Root and owned children   References   Provider        Repository
User        users                     none         UserProvider    UserRepository
Audit       audit_events              User by ID   none            AuditRepository
Order       orders, order_lines       User by ID   OrderProvider   OrderRepository
```

## Creating and restoring

`NewUser` admits new input under today's rules. When lifecycle rules grow, give the type private
state, transition methods and an explicit restore function; until then, restoring maps exported
fields directly. Restoring keeps identity, history and timestamps and never re-applies today's
admission rules, normalizes again, fills missing history with the current time or runs lazy queries.
A row valid when stored stays restorable under stricter rules; only an invalid stored shape is
reported as corrupt, never silently repaired.

Domain takes `now` as an argument and reads no clock, environment, connection or global logger. The
service calls `time.Now()` and passes the same `now` to every coupled decision.

## Example

`internal/core/domain/user.go` imports `net/mail`, `strings`, `time`, `unicode/utf8` and `apperror`.
Its policies need project agreement: trimmed input, at most 100 name runes, one mailbox without
display name and a lowercased email, though lowercasing the local part is not universal email
semantics. Normalization, lookup and the unique storage key must agree.

```go
package domain

type User struct {
    ID        int
    Name      string
    Email     string
    CreatedAt time.Time
}

func NewUser(id int, name, email string, now time.Time) (*User, error) {
    name = strings.TrimSpace(name)
    email = strings.ToLower(strings.TrimSpace(email))
    if id < 0 || name == "" || utf8.RuneCountInString(name) > 100 || now.IsZero() {
        return nil, apperror.Fail(apperror.Invalid, "invalid_user", "Invalid user")
    }
    address, err := mail.ParseAddress(email)
    if err != nil || address.Name != "" || address.Address != email {
        return nil, apperror.Fail(apperror.Invalid, "invalid_user", "Invalid user")
    }
    return &User{ID: id, Name: name, Email: email, CreatedAt: now.UTC()}, nil
}

type Users []*User
```

Wrong, as the first function puts transport and storage in domain and the last line skips `NewUser`:

```go
func CreateUser(r *http.Request, db *sql.DB) error {
    _, err := db.ExecContext(r.Context(), "INSERT INTO users (name) VALUES ($1)",
        r.FormValue("name"))
    return err
}

u := &domain.User{Name: req.Name, Email: req.Email}
```

## Related files

- [dependencies.md](dependencies.md): domain imports neither port package.
- [behavior-ownership.md](behavior-ownership.md): what a service checks and who owns compound rules.
- [types.md](types.md): entity pointers and named collections such as `Users`, in every layer.
- [errors.md](errors.md): `apperror` kinds; [service.md](service.md): where `time.Now()` is called.
