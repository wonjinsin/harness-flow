# Runnable Go example

A user and its audit row are created in one transaction, then read and listed over real HTTP and
SQLite, with no mock production adapter, external service or generated code. It follows the core
reference files, with ServeMux instead of Chi, `database/sql` and SQLite instead of Ent and
PostgreSQL, and `log/slog` instead of Zerolog, keeping the routes, envelope, codes and log records.

## Commands

Go 1.23+, a C compiler (Xcode Command Line Tools on macOS) and `CGO_ENABLED=1` are required by
`github.com/mattn/go-sqlite3`. Do not set `GODEBUG=httpmuxgo121=1`: the routes use method
patterns. The lint step needs golangci-lint v2.

```sh
cd skills/setup/examples/go
CGO_ENABLED=1 go test -race ./...
CGO_ENABLED=1 go vet ./...
CGO_ENABLED=1 golangci-lint run --config .golangci.yml ./...

database_dir="$(mktemp -d)"
CGO_ENABLED=1 go run ./cmd/migrate -database "$database_dir/users.db"
CGO_ENABLED=1 go run ./cmd/api -listen 127.0.0.1:8080 -database "$database_dir/users.db"
```

Run `cmd/migrate` first: it applies each `migrations/` file once, recorded in `schema_migrations`.
The API creates no tables, so until then `/healthz` is 200 but `/users` calls reaching the database
are 500. `-database` is a file path, not a DSN. Logs go to stdout as JSON lines. Ctrl-C stops
admission, drains handlers for up to ten seconds and closes the database, and so does SIGTERM to a
built binary (`go run` does not pass it on). **Keep this unauthenticated service on loopback.**

## HTTP walkthrough, from a second terminal

```sh
api=http://127.0.0.1:8080
post() { curl -i -X POST "$api/users" -H 'Content-Type: application/json' -d "$1"; }
curl -i "$api/healthz"                                  # 200 OK
post '{"name":"  Alice  ","email":"ALICE@Example.com"}' # 201 User created, Location: /users/1
curl -i "$api/users/1"                                  # 200 User retrieved
curl -i "$api/users?limit=1"                            # 200 Users retrieved
post '{"name":"Another","email":"alice@example.com"}'   # 409 Email already exists
post '{"name":" ","email":"broken"}'                    # 400 Invalid user
curl -i "$api/users/999"                                # 404 User not found
curl -i -X DELETE "$api/users/1"                        # 405 Method not allowed, Allow: GET, HEAD
```

Every response body, failures and router 404/405 included, is the four-field envelope of
[http-contract.md](../../references/go/http-contract.md), wrapped here for width:

```json
{"transaction_id":"20261207202501240VYRY9","response_code":"0201","message":"User created",
 "result":{"id":1,"name":"Alice","email":"alice@example.com",
 "created_at":"2026-12-07T11:25:01.240825Z"}}
```

A body over 1 MiB, an unknown field, a trailing value or an array returns 400 "Invalid JSON body".
A store failure returns 500 "Internal server error" and logs its code and `stack`, never driver
text. A path ServeMux would redirect to its cleaned form, such as `/users/./1`, gets 404 instead.

## Code map

| Owner | Files |
| --- | --- |
| Entry points | `cmd/api/` composes and runs the API; `cmd/migrate/` applies `migrations/` |
| Core | `internal/core/`: `domain/`, `port/in/`, `port/out/`, `service/` |
| HTTP | `internal/adapter/in/http/`: `router.go`, `handler/`, `dto/`, `middleware/` |
| SQLite | `internal/adapter/out/persistence/sqlite/`: `db/`, `provider/`, `repository/` |
| Shared | `internal/pkg/`: `apperror/`, `logger/` (execution ID, slog handler), `httpresponse/` |

## Choices of this example

- A name holds no NUL, where SQLite's `length()` stops, and an email has at most 254 bytes;
  lowercasing the whole email is this example's policy, not a proof of ownership.
- Times are stored as fixed-width UTC text (`db.TimeLayout`), so text order is time order.
- SQLite names the failed column only in message text, which classification never reads, so a
  unique violation means `email_conflict` only while email is the one unique column.
- Every connection sets `_foreign_keys=on`, `_busy_timeout=5000` and `_txlock=immediate`; calls
  queue for the one connection, so an outer-`ctx` call in a transaction waits until `ctx` ends.

## Tests and limits

`TestTransactor_WithinTransaction` covers joining, rollbacks, cancellation and a commit error,
`TestUserRepository_Insert` an eight-way duplicate-email race, and `TestNewRouter` the real router,
middleware, service and SQLite through the walkthrough's statuses, a store 500, a panic and a
canceled request. Each database test migrates its own `t.TempDir()` file. No test runs `cmd/api`.

This is local evidence for the request and transaction paths, not production readiness. SQLite
proves nothing about Chi, Ent, PostgreSQL or Zerolog, and one connection nothing about
multi-process contention, durability or load; run the selected adapters for those. The audit row
is no event publisher or tamper-proof log. Nothing authenticates, authorizes, encrypts or limits
requests: anyone who reaches the server can read its users.

## Related files

- [source-tree.md](../../references/go/source-tree.md): the layout this module follows.
- [errors.md](../../references/go/errors.md) and [logging.md](../../references/go/logging.md).
- [persistence.md](../../references/go/persistence.md): migrations, providers and repositories.
- [transactions.md](../../references/go/transactions.md) and the runner in
  [database-sql.md](../../references/go/when/database-sql.md).
- [testing.md](../../references/go/testing.md): what each test checks.
