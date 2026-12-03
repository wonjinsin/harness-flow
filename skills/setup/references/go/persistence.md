# Persistence

Providers read one aggregate and repositories write it; neither calls the other
([responsibilities.md](responsibilities.md)). Code: [ent-provider.md](when/ent-provider.md) and
[ent-repository.md](when/ent-repository.md), Ent only, or [database-sql.md](when/database-sql.md),
`database/sql` only.

## Reads and writes

- A missing row is `apperror.Fail(apperror.NotFound, "user_not_found", "User not found")` from
  `FindByID`, never `(nil, nil)`; no rows from `List` is success.
- `List(ctx, offset, limit)` orders by `(created_at, id)` ascending, a unique tie-breaker, and
  returns at most `limit` rows. The service asks for `Limit+1`, and `NewUserPage` turns the extra
  row into `HasMore` ([ports.md](ports.md)); a page length is never a total.
- `Insert` always inserts and returns the stored value with its new ID; it never updates or upserts,
  whatever ID the value holds.
- Mappers convert rows both ways, handling null columns, enum codes and the version column, without
  lazy queries; restoring follows [domain.md](domain.md).

## Aggregate scope

Two kinds of method may skip the whole aggregate ([domain.md](domain.md)), each named for its job: a
set-based bulk write on one table, such as `ExpireOverdueOrders`, and a projection of IDs, dates or
counts, such as order counts per user ID. Neither joins another aggregate. To show another
aggregate's data, page your own rows, then load the others by ID set through their provider: one
query per aggregate type, never one per row (N+1).

## Uniqueness

The database constraint decides uniqueness. A service precheck, such as looking up the email first,
only improves feedback, because two requests can both find no row. Name the constraint, since the
repository maps only its violation to `apperror.Conflict` ([errors.md](errors.md)):

```sql
ALTER TABLE users
    ADD CONSTRAINT users_email_key UNIQUE (email);
```

A bulk import may upsert on that constraint, such as `UserRepository.UpsertByEmail(ctx, users)`: a
known email updates its row and a new one inserts. Build each user with `NewUser`, then send each
email once per batch. The update lists its columns and advances any version column, never touching
the ID or creation time. It overwrites without checking a loaded version, so use it only when no
rule depends on the stored row; otherwise load, change and save each user. A single user still
uses `Insert` or `Update`.

## Concurrent updates

A load, change and save writes only if the row still has the version it loaded, and advances it; an
in-memory aggregate cannot stop another process from saving in between:

```sql
UPDATE orders
   SET status = $3, version = version + 1
 WHERE id = $1
   AND version = $2;
```

Exactly one affected row is success. Zero rows is `apperror.Conflict`, also when the row was
deleted; the caller reloads, and a deleted row then reports not-found.

## Migrations

Schema changes are reviewed, versioned migration files run as a separate step by `cmd/migrate`, with
the existing engine and directory; a generated diff is only a proposal.

Wrong, as the query joins another aggregate and a missing user becomes `(nil, nil)`:

```go
const findUser = `SELECT u.id, u.name, o.total FROM users u
    JOIN orders o ON o.user_id = u.id WHERE u.id = $1`

if errors.Is(err, sql.ErrNoRows) {
    return nil, nil
}
```

## Related files

- [ports.md](ports.md): the ports; [domain.md](domain.md): aggregates and restoring.
- [transactions.md](transactions.md): writes that must succeed or fail together.
- [postgresql.md](when/postgresql.md), PostgreSQL only: classifying `users_email_key` violations.
