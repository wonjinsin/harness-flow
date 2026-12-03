# Testing

Tests check what callers can observe: returned values and errors, stored rows, responses and log
records. A mock's call count, a mocked `Rollback()` or a mocked commit error proves only the code
under test, never the database or transport.

## Where each check runs

Tests sit beside their owners, and tests that need a running database in `test/integration/` behind
the `integration` build tag ([source-tree.md](source-tree.md)); nothing is exported just for tests.

- Domain: table tests of constructors and transitions, with a fixed `now`.
- Services: a small stateful double per outbound port; check results and stored state, and calls
  only when they protect behavior, such as no write after a rejection. Services read the clock
  themselves, so check relations such as `user.CreatedAt.Equal(audit.OccurredAt)`.
- HTTP: the actual router and middleware via `httptest`; an inbound-port double for mapping cases.
- Duplicate races, rollbacks and version conflicts: a real database of the deployed engine.

## Rules

- One `TestXxx` per function or method under test (`TestNewUser`, `TestUserService_CreateUser`);
  split its cases into `t.Run` subtests.
- Call `t.Parallel()` once, at the top of a test that shares no mutable state; subtests stay
  sequential. Skip it when the test or a subtest uses `t.Setenv`, a shared database, or mutable
  package globals.
- A failure case checks its `Code` via `errors.As`, past every wrap, and that no usable value came
  back; `err != nil` alone proves nothing ([errors.md](errors.md)).
- Concurrent actors reach a barrier, a channel or condition, before the conflicting step; no sleeps.

```go
func TestNewUser(t *testing.T) {
    t.Parallel()
    now := time.Date(2026, 11, 16, 11, 13, 53, 0, time.UTC)
    for _, tc := range []struct{ name, userName, email string }{
        {"blank name", "  ", "kim@example.com"},
        {"name over 100 runes", strings.Repeat("a", 101), "kim@example.com"},
        {"malformed email", "Kim", "kim"},
    } {
        t.Run(tc.name, func(t *testing.T) {
            user, err := domain.NewUser(0, tc.userName, tc.email, now)
            var appErr *apperror.Error
            if user != nil || !errors.As(err, &appErr) || appErr.Code != "invalid_user" {
                t.Fatalf("NewUser() = %v, %v; want nil and invalid_user", user, err)
            }
        })
    }
}
```

## HTTP and logs

Through the actual router, compare decoded JSON values, not text:

- The four response fields and the status, checked separately, for success, each `Kind`, an unknown
  error's 500, 404, 405, a recovered panic and a serialization failure; DTO field names, `[]` for an
  empty list and no internal fields.
- Empty, `null`, array, unknown-field and trailing-value bodies; bad path and query numbers.
- The use case runs once, and a canceled request gets no response.
- One record per request from the middleware and none from the handler: keys in order, the real
  `caller`, the handed-over error once, and for a 5xx a `stack` naming the failing line.
- `NewTransactionID` with fixed times: zero-padded milliseconds and a UTC input shown in `+09:00`,
  also across a new year.
- A synthetic password inside a driver error appears in no response body, header or log record, and
  no response carries a `Code` or `stack`.

## Database

- Providers and repositories: a new ID comes back, times round-trip, a missing row is `NotFound`, an
  empty list succeeds, equal `created_at` values order by `id`, another constraint's violation is
  not `Conflict`, and classification still finds the typed driver error behind ORM wrappers.
- Transactions: a nested call joins and only the outermost commits; a swallowed joined error still
  rolls back; a failed child insert leaves no root row; a commit error reaches the caller as an
  error, never a success. Check rollbacks from outside the transaction.
- Races: two actors both find no row at a barrier, then insert, and exactly one wins; two actors
  load the same version, then save, and exactly one updates a row.
- PostgreSQL setup: [postgresql.md](when/postgresql.md), PostgreSQL only.

[user_test.go](../../examples/go/internal/adapter/out/persistence/sqlite/repository/user_test.go) in
the example shows these shapes on SQLite only: `TestAuditConstraintFailureRollsBackFirstWrite`,
`TestNestedRunnerJoinsOuterTransaction`, `TestSwallowedJoinedErrorRollsBackOuterTransaction`,
`TestProviderReadsUncommittedWriteThroughTransactionContext` and
`TestConcurrentOrdinaryCallDoesNotBorrowTransactionScope`.

## Commands

```sh
go test ./internal/...
go test -race ./internal/...
go test -tags=integration -count=1 ./test/integration/...
go vet ./...
```

`-count=1` keeps a cached pass from standing in for a database run; `-race` finds shared-memory
races, not lost database updates.

## Related files

- [errors.md](errors.md): `Kind` and `Code`; [logging.md](logging.md): record keys and `stack`.
- [transactions.md](transactions.md): joining; [persistence.md](persistence.md): versions.
