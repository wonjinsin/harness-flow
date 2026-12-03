# Errors

Every layer reports failures with `apperror.Error` from `internal/pkg/apperror`, which imports only
the standard library. A project that already has a correct error mechanism (stable categories, kept
causes, a safe public mapping) keeps it under these rules; never add a second error system.

```go
type Kind int

const (
    Internal Kind = iota // no status of its own: 500, or 504 for a deadline
    Invalid
    NotFound
    Conflict
    Forbidden
    Unavailable
)

type Error struct {
    Kind    Kind
    Code    string
    Message string
    cause   error
    stack   []uintptr
}

func Fail(kind Kind, code, message string) error { return newError(kind, code, message, nil) }

func Wrap(kind Kind, code, message string, cause error) error {
    return newError(kind, code, message, cause)
}

func newError(kind Kind, code, message string, cause error) *Error {
    pcs := make([]uintptr, 32)
    n := runtime.Callers(3, pcs) // skip Callers, newError and Fail or Wrap
    return &Error{Kind: kind, Code: code, Message: message, cause: cause, stack: pcs[:n]}
}

func (e *Error) Error() string {
    if e.cause == nil {
        return e.Code
    }
    return e.Code + ": " + e.cause.Error()
}

func (e *Error) Unwrap() error { return e.cause }

func (e *Error) Stack() []uintptr { return e.stack }
```

- `Code` is snake_case, such as `invalid_user`, for logs and tests and never reaches the response;
  `Message` is a capitalized sentence, such as "Invalid user", sent as the response `message`. Both,
  like any wrapping text, are fixed developer text, never input values or driver text.
- `Error()` and `Stack()` are for logs only ([logging.md](logging.md)); no response carries them.
- Callers and tests branch on `Kind` and `Code` via `errors.As`, never on text or driver types.

## Who creates which error

- Domain and service code create rule failures with `Fail` ([domain.md](domain.md)).
- An adapter classifies a driver, ORM or client error by structured values (a typed error, SQLSTATE,
  constraint name), never by message text, and only the failure it recognizes: a duplicate email key
  becomes `Conflict`, not every constraint failure. Anything else becomes `Internal` with a step
  code such as `insert_user_failed`, context errors and `ErrTransactionRollbackOnly` included.
- The cause keeps only parts that cannot hold secrets or user data: the context error, SQLSTATE,
  constraint name or Go type, as in `sqlstate 42P01` or `*net.OpError`, never the driver's message.

## HTTP status

Only the HTTP adapter maps a Kind to a status, in `httpStatus` beside the handler's `fail`
([http-handler.md](http-handler.md)); it imports `context`, `errors`, `net/http` and `apperror`:

```go
var kindStatus = map[apperror.Kind]int{
    apperror.Invalid:     http.StatusBadRequest,
    apperror.NotFound:    http.StatusNotFound,
    apperror.Conflict:    http.StatusConflict,
    apperror.Forbidden:   http.StatusForbidden,
    apperror.Unavailable: http.StatusServiceUnavailable,
}

func httpStatus(err error) (int, string) {
    var appErr *apperror.Error
    if errors.As(err, &appErr) && kindStatus[appErr.Kind] != 0 {
        return kindStatus[appErr.Kind], appErr.Message
    }
    if errors.Is(err, context.DeadlineExceeded) {
        return http.StatusGatewayTimeout, "Request timed out"
    }
    return http.StatusInternalServerError, "Internal server error"
}
```

A child deadline on a live request maps to 504; a canceled request gets no response. Neither 504 nor
500 proves that a write did not commit.

## Related files

- [http-handler.md](http-handler.md): `fail`; [testing.md](testing.md): error assertions.
- [postgresql.md](when/postgresql.md), PostgreSQL only: SQLSTATE classification under `dao/`.
