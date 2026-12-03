# Logging

Each record is one compact JSON object of top-level scalars on one physical line, through one
concurrency-safe writer. An existing accepted log format stays until an approved migration, with no
second logger. Zerolog setup: [zerolog.md](when/zerolog.md), Zerolog only.

## Execution ID

`transaction_id` names one inbound execution: an HTTP request, worker job run or CLI run. Its owner
generates it once at admission, never from a client header; the execution's responses and records
reuse it. It only correlates: not a database transaction, uniqueness key or idempotency key. It has
22 characters, the admission time as 17 digits to the millisecond plus 5 cryptographically random
ASCII letters or digits: `20261116201353364a7K2m`. The prefix and each record's `time` share one
explicit zone, `+09:00` by default. Entropy failure stops admission with a 503 envelope and an empty
`transaction_id`. This `internal/pkg/logger` code imports only `context`, `crypto/rand` and `time`:

```go
var location = time.FixedZone("KST", 9*60*60)

type transactionIDKey struct{}
type errorKey struct{}

func NewTransactionID(now time.Time) (string, error) {
    const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
    stamp := now.In(location).Format("20060102150405.000")
    id := []byte(stamp[:14] + stamp[15:])
    var b [1]byte
    for len(id) < 22 {
        if _, err := rand.Read(b[:]); err != nil {
            return "", err
        }
        if b[0] < 248 { // 248 = 4 * 62 keeps every character equally likely
            id = append(id, alphabet[b[0]%62])
        }
    }
    return string(id), nil
}

func WithTransactionID(ctx context.Context, id string) context.Context {
    return context.WithValue(ctx, transactionIDKey{}, id)
}

func TransactionID(ctx context.Context) string {
    id, _ := ctx.Value(transactionIDKey{}).(string)
    return id
}

// WithErrorSlot returns ctx with a slot for SetError and a function that reads the slot.
func WithErrorSlot(ctx context.Context) (context.Context, func() error) {
    slot := new(error)
    return context.WithValue(ctx, errorKey{}, slot), func() error { return *slot }
}

// SetError hands err to the logging middleware; without a slot it does nothing.
func SetError(ctx context.Context, err error) {
    if slot, ok := ctx.Value(errorKey{}).(*error); ok {
        *slot = err
    }
}
```

## Records

Keys follow this order, absent ones omitted: `time`, `level`, `transaction_id`, `method`, `route`,
`status`, `response_code`, `duration_ms`, `message`, `caller`, `error`, `stack`, then other details.

- `time` has the date, millisecond time and zone: `2026-11-16T20:13:54.382+09:00`. `caller` is the
  file name, line and function of the real logging call, past any logging wrapper.
- `stack` joins with `\n` this module's frames, in the `caller` form, from where the error was made.
- HTTP records add `method`, the route pattern such as `/users/{id}` (never the raw path), `status`,
  `response_code` and whole-millisecond `duration_ms`; a client-canceled request has no `status`.
  Worker and CLI records add none of these.
- Details are scalars chosen by the writing call, never structs, payloads, `operation`, `query` or
  `additional_info`; a repeated, overriding or nested one is rejected before writing.
- Never log bodies, authentication headers, cookies, query strings, DSNs, SQL parameters or
  credentials. An access record is not an audit record.

## Owners

The logging middleware writes one record per HTTP request after the handler returns
([http-middleware.md](when/http-middleware.md), Chi and Zerolog), at `info`, or `error` for a 5xx. A
failed request adds `error`, the `err.Error()` of what `SetError` handed over, and a 5xx also
`stack` from its `apperror.Error` ([errors.md](errors.md)); an empty slot, as after a renderer
failure, adds neither. The route and the error's prefix, such as `create user:`, name the feature.
Only the renderer's two records ([http-contract.md](http-contract.md)) also log during a request.
Worker jobs and CLI runs log a failure once where they start. Core and outbound adapters never log.

Wrapped here for width, with the stack cut short; each record is one physical line:

```json
{"time":"2026-11-16T20:13:54.382+09:00","level":"error","transaction_id":"20261116201353364a7K2m",
 "method":"POST","route":"/users/","status":503,"response_code":"0503","duration_ms":1018,
 "message":"http request completed","caller":"http_logger.go:41 RequestLogger",
 "error":"create user: user_store_unavailable: sqlstate 57014",
 "stack":"user.go:57 UserRepository.Insert\nuser.go:40 UserService.CreateUser.func1\n..."}
```

## Related files

- [http-handler.md](http-handler.md): `fail`; [http-contract.md](http-contract.md): the renderer.
